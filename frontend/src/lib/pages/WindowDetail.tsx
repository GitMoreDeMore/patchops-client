import React, { useState, useEffect, useRef, useMemo } from "react";
import { invoke } from "../wails";
import type { MaintenanceWindow, WindowTask, WindowTarget, ManagedInstance, ExecutionRecord, TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import StatusIndicator from "../components/StatusIndicator";
import DrawerPanel from "../components/DrawerPanel";

interface Props {
  windowId: string;
  onNavigate: (tab: TabId, context?: any) => void;
}

function taskLabel(taskArn: string): string {
  const parts = taskArn.split("/");
  return parts[parts.length - 1] || taskArn;
}


function TargetCard({ target, onNavigate }: { target: WindowTarget; onNavigate: Props["onNavigate"] }) {
  const [expanded, setExpanded] = useState(false);
  const [instances, setInstances] = useState<ManagedInstance[] | null>(null);
  const [loading, setLoading] = useState(false);
  const loadedRef = useRef(false);

  async function toggle() {
    if (!expanded && !loadedRef.current) {
      loadedRef.current = true;
      setLoading(true);
      try {
        const result = await invoke<ManagedInstance[]>("resolve_target_instances", {
          windowId: target.window_id,
          targetId: target.window_target_id,
        });
        setInstances(result);
      } catch {
        setInstances([]);
      } finally {
        setLoading(false);
      }
    }
    setExpanded(e => !e);
  }

  const filterSummary = target.targets.map(t => `${t.key}: ${t.values.join(", ")}`).join(" · ");

  return (
    <div className="target-card-v2">
      <button className="target-card-header" onClick={toggle}>
        <div className="target-card-left">
          <span className="target-type-pill">{target.resource_type.replace("_", " ")}</span>
          <span className="target-filter-summary">{filterSummary}</span>
        </div>
        <div className="target-card-right">
          {instances !== null && !loading && (
            <span className="target-count">{instances.length} instance{instances.length !== 1 ? "s" : ""}</span>
          )}
          <svg className={`target-chevron${expanded ? " open" : ""}`} width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="6 9 12 15 18 9"/>
          </svg>
        </div>
      </button>
      {expanded && (
        <div className="target-instance-list">
          {loading ? (
            <div className="target-loading">Resolving instances…</div>
          ) : instances && instances.length > 0 ? (
            instances.map(inst => (
              <div key={inst.instance_id} className="target-instance-row clickable"
                onClick={() => onNavigate("server-detail", { instanceId: inst.instance_id, instanceName: inst.name || inst.instance_id })}>
                <StatusIndicator status={inst.ping_status} />
                <span className="target-inst-name">{inst.name || inst.instance_id}</span>
                <span className="target-inst-id">{inst.instance_id}</span>
                <span className="target-inst-platform">{inst.platform}</span>
                {inst.ip_address && <span className="target-inst-ip">{inst.ip_address}</span>}
              </div>
            ))
          ) : (
            <div className="target-loading">No instances resolved</div>
          )}
        </div>
      )}
    </div>
  );
}

export default function WindowDetail({ windowId, onNavigate }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["windows", "executions"]);
  const [mw, setMw] = useState<MaintenanceWindow | null>(null);
  const [tasks, setTasks] = useState<WindowTask[]>([]);
  const [targets, setTargets] = useState<WindowTarget[]>([]);
  const [executions, setExecutions] = useState<ExecutionRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [drawerTask, setDrawerTask] = useState<WindowTask | null>(null);
  const [taskParams, setTaskParams] = useState<Record<string, string[]> | null>(null);
  const [loadingParams, setLoadingParams] = useState(false);
  const [docContent, setDocContent] = useState<string | null>(null);

  useEffect(() => {
    load();
  }, [windowId, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      const [windows, t, tgt, execs] = await Promise.all([
        invoke<MaintenanceWindow[]>("list_maintenance_windows_cached"),
        invoke<WindowTask[]>("list_window_tasks_cached", { windowId }),
        invoke<WindowTarget[]>("list_window_targets_cached", { windowId }),
        invoke<ExecutionRecord[]>("list_window_executions_cached", { windowId }),
      ]);
      setMw(windows.find(w => w.window_id === windowId) ?? null);
      setTasks(t);
      setTargets(tgt);
      setExecutions(execs);
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  async function openTaskDrawer(task: WindowTask) {
    setDrawerTask(task);
    setTaskParams(null);
    setDocContent(null);
    setLoadingParams(true);
    try {
      const params = await invoke<Record<string, string[]>>("get_window_task_parameters", {
        windowId: task.window_id,
        taskId: task.window_task_id,
      });
      setTaskParams(params);
    } catch {
      setTaskParams({});
    } finally {
      setLoadingParams(false);
    }
    const docName = taskLabel(task.task_arn);
    try {
      const detail = await invoke<{ content: string }>("get_ssm_document_cached", { documentName: docName });
      if (detail?.content) setDocContent(detail.content);
    } catch {
      // not a custom document we collect — ignore
    }
  }

  const patchOperation = useMemo(() => {
    if (mw?.patch_operation) return mw.patch_operation;
    const ops = tasks.map(t => t.operation).filter(Boolean);
    if (ops.includes("Install")) return "Install";
    if (ops.includes("Scan")) return "Scan";
    return "";
  }, [mw, tasks]);

  if (loading && !mw) {
    return (
      <div className="page">
        <div className="placeholder"><div className="spinner" /><p>Loading window details...</p></div>
      </div>
    );
  }

  if (error || !mw) {
    return (
      <div className="page">
        <div className="error-section">
          <p className="error-msg">{error || "Window not found"}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{mw.name}</h2>
        <div className="page-sync-status">
          {lastUpdated && <span className="sync-age">Updated {lastUpdated}</span>}
          <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
          </button>
        </div>
      </div>
      <div className="info-grid">
        <div className="info-item">
          <span className="info-label">Window ID</span>
          <span className="info-value mono">{mw.window_id}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Schedule</span>
          <span className="info-value mono">{mw.schedule}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Duration</span>
          <span className="info-value">{mw.duration_hours}h</span>
        </div>
        <div className="info-item">
          <span className="info-label">Cutoff</span>
          <span className="info-value">{mw.cutoff_hours}h</span>
        </div>
        <div className="info-item">
          <span className="info-label">Status</span>
          <span className={`info-value ${mw.enabled ? "enabled" : "disabled"}`}>{mw.enabled ? "Enabled" : "Disabled"}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Patch Operation</span>
          <span className="info-value">{patchOperation || "—"}</span>
        </div>
        {mw.next_execution_time && (
          <div className="info-item">
            <span className="info-label">Next Run</span>
            <span className="info-value">{mw.next_execution_time}</span>
          </div>
        )}
      </div>

      <div className="grid-2col" style={{ marginTop: 16 }}>
        {/* ── Left: Targets + Pipeline ── */}
        <div>
          <div className="section">
            <h3>Targets ({targets.length})</h3>
            {targets.length === 0 ? (
              <p className="empty-text">No targets registered</p>
            ) : targets.map(target => (
              <TargetCard key={target.window_target_id} target={target} onNavigate={onNavigate} />
            ))}
          </div>

          <div className="section" style={{ marginTop: 16 }}>
            <h3>Task Pipeline ({tasks.length} steps)</h3>
            {tasks.length === 0 ? (
              <p className="empty-text">No tasks registered</p>
            ) : (
              <div className="pipeline">
                {tasks.map((task, i) => (
                  <div key={task.window_task_id}>
                    <div className="pipeline-step clickable" onClick={() => openTaskDrawer(task)}>
                      <div className="step-number">{i + 1}</div>
                      <div className="step-content">
                        <div className="step-name">{task.name || taskLabel(task.task_arn)}</div>
                        <div className="step-meta">
                          <span className="step-type">{task.task_type}</span>
                          <span>Priority: {task.priority}</span>
                          <span>Concurrency: {task.max_concurrency}</span>
                          <span>Max Errors: {task.max_errors}</span>
                        </div>
                      </div>
                      <svg className="step-chevron" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                        <polyline points="9 18 15 12 9 6"/>
                      </svg>
                    </div>
                    {i < tasks.length - 1 && <div className="pipeline-connector" />}
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* ── Right: Executions ── */}
        <div className="section">
          <h3>Execution History ({executions.length})</h3>
          {executions.length === 0 ? (
            <p className="empty-text">No executions recorded</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Execution ID</th>
                    <th style={{ width: 100 }}>Status</th>
                    <th>Started</th>
                    <th>Ended</th>
                  </tr>
                </thead>
                <tbody>
                  {executions.map(ex => (
                    <tr
                      key={ex.window_execution_id}
                      className="clickable"
                      onClick={() => onNavigate("executions", { windowId, executionId: ex.window_execution_id })}
                    >
                      <td className="mono">{ex.window_execution_id}</td>
                      <td><StatusIndicator status={ex.status} /></td>
                      <td>{ex.start_time}</td>
                      <td>{ex.end_time ?? "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      <DrawerPanel
        open={!!drawerTask}
        onClose={() => setDrawerTask(null)}
        title={drawerTask ? (drawerTask.name || taskLabel(drawerTask.task_arn)) : ""}
        subtitle={drawerTask?.window_task_id}
      >
        {drawerTask && (
          <>
            <div className="drawer-meta-grid">
              <span className="drawer-meta-key">Task ID</span>
              <span className="drawer-meta-val mono">{drawerTask.window_task_id}</span>
              <span className="drawer-meta-key">Document</span>
              <span className="drawer-meta-val mono">{taskLabel(drawerTask.task_arn)}</span>
              <span className="drawer-meta-key">Task ARN</span>
              <span className="drawer-meta-val mono">{drawerTask.task_arn}</span>
              <span className="drawer-meta-key">Task Type</span>
              <span className="drawer-meta-val">{drawerTask.task_type}</span>
              {drawerTask.operation && (
                <>
                  <span className="drawer-meta-key">Operation</span>
                  <span className="drawer-meta-val">{drawerTask.operation}</span>
                </>
              )}
              <span className="drawer-meta-key">Priority</span>
              <span className="drawer-meta-val">{drawerTask.priority}</span>
              <span className="drawer-meta-key">Max Concurrency</span>
              <span className="drawer-meta-val">{drawerTask.max_concurrency}</span>
              <span className="drawer-meta-key">Max Errors</span>
              <span className="drawer-meta-val">{drawerTask.max_errors}</span>
            </div>
            <div className="drawer-output-label">Parameters</div>
            {loadingParams ? (
              <div className="drawer-loading"><div className="spinner" /></div>
            ) : taskParams && Object.keys(taskParams).length > 0 ? (
              <div className="drawer-meta-grid">
                {Object.entries(taskParams).map(([key, values]) => (
                  <React.Fragment key={key}>
                    <span className="drawer-meta-key">{key}</span>
                    <span className="drawer-meta-val">
                      {values.length === 1 && values[0].length < 100
                        ? <span className="mono">{values[0]}</span>
                        : <pre className="drawer-output">{values.join("\n")}</pre>
                      }
                    </span>
                  </React.Fragment>
                ))}
              </div>
            ) : (
              <p className="empty-text">No parameters configured</p>
            )}
            {docContent && (
              <>
                <div className="drawer-output-label">Document Content</div>
                <pre className="drawer-output">{docContent}</pre>
              </>
            )}
          </>
        )}
      </DrawerPanel>
    </div>
  );
}
