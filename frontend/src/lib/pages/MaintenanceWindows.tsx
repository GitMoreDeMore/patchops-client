import React, { useState, useEffect, useRef, useMemo } from "react";
import { invoke, listen } from "../wails";
import type {
  MaintenanceWindow, WindowTask, WindowTarget, ManagedInstance,
  ExecutionRecord, ExecutionTaskDetail, TaskInvocation, CommandStep,
  ComplianceDelta, PatchRunStatus, InstancePatchStatus, TabId,
} from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import StatusIndicator from "../components/StatusIndicator";
import DrawerPanel from "../components/DrawerPanel";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  demoMode?: boolean;
  onNavigate: (tab: TabId, context?: any) => void;
  autoSelectWindowId?: string;
  autoStartMonitorWindowId?: string;
  autoTab?: string;
  autoExecutionId?: string;
}

type DetailTab = "configure" | "history" | "live";

// ── Helpers ──────────────────────────────────────────────────────────────────

function formatNextRun(iso: string): string {
  try {
    const d = new Date(iso);
    if (isNaN(d.getTime())) return iso;
    const dayNames = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
    const monthNames = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
    const day = dayNames[d.getUTCDay()];
    const month = monthNames[d.getUTCMonth()];
    const date = d.getUTCDate();
    const hours = d.getUTCHours();
    const minutes = d.getUTCMinutes();
    const ampm = hours >= 12 ? "PM" : "AM";
    const h12 = hours % 12 || 12;
    const mm = minutes.toString().padStart(2, "0");
    return `${day}, ${month} ${date} at ${h12}:${mm} ${ampm} UTC`;
  } catch {
    return iso;
  }
}

function taskLabel(taskArn: string): string {
  const parts = taskArn.split("/");
  return parts[parts.length - 1] || taskArn;
}

function demoOutput(inst: InstancePatchStatus): string {
  if (inst.status === "PENDING") return "(waiting to start)";
  if (inst.detail.startsWith("Running AWS-RunPowerShellScript"))
    return `Invoke-Command started\nChecking disk space... OK (42 GB free)\nChecking services... OK\nPre-check passed.`;
  if (inst.detail.startsWith("Running AWS-RunPatchBaseline"))
    return `Starting AWS-RunPatchBaseline\nScanning for missing patches...\nFound applicable patches\nDownloading updates...\nInstalling patches...\nReboot required, rebooting now...`;
  if (inst.status === "FAILED")
    return `Running AWS-RunPatchBaseline\nPatches installed, initiating reboot...\nWaiting for instance to come back online...\nERROR: Instance did not respond within 900 seconds\nStatus: FAILED — Reboot timed out after 900s`;
  if (inst.status === "SUCCESS" && inst.detail.includes("patches installed"))
    return `AWS-RunPatchBaseline complete\n${inst.detail}\nAll services verified healthy\nPost-check passed.`;
  return inst.detail || "(no output)";
}

// ── Target Card (expandable, resolves instances) ─────────────────────────────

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

// ── Task Section (execution history accordion) ───────────────────────────────

function TaskSection({ task, onInvocationClick }: {
  task: ExecutionTaskDetail;
  onInvocationClick: (inv: TaskInvocation) => void;
}) {
  const [expanded, setExpanded] = useState(true);
  const docName = task.task_arn.split(":document/").pop() || task.task_arn;

  const invocationColumns = [
    { key: "display_instance", label: "Instance", sortable: true, filterable: true },
    { key: "status", label: "Status", sortable: true, filterable: true, width: "150px", render: (v: string) => <StatusIndicator status={v} /> },
    { key: "status_detail", label: "Detail", sortable: true, filterable: true },
    { key: "start_time", label: "Started", sortable: true, filterable: true },
  ];

  return (
    <div className="task-section">
      <button
        className={`task-section-header${expanded ? " expanded" : ""}`}
        onClick={() => setExpanded(!expanded)}
      >
        <span className="task-expand-icon">{expanded ? "▼" : "▶"}</span>
        <span className="task-priority">Priority {task.priority}</span>
        <span className="task-label">{task.task_label}</span>
        <StatusIndicator status={task.status} />
        <span className="task-doc-name">{docName}</span>
      </button>
      {expanded && (
        <div className="task-section-body">
          {task.invocations.length === 0 ? (
            <div className="task-no-invocations">No per-instance data available</div>
          ) : (
            <DataTable
              columns={invocationColumns}
              rows={task.invocations.map(inv => ({ ...inv, display_instance: inv.instance_name || inv.instance_id }))}
              emptyMessage="No invocations"
              onRowClick={(row) => onInvocationClick(row as TaskInvocation)}
            />
          )}
        </div>
      )}
    </div>
  );
}

// ── Step Section (command step output accordion) ─────────────────────────────

function StepSection({ step, commandId, instanceId }: {
  step: CommandStep;
  commandId: string;
  instanceId: string;
}) {
  const [expanded, setExpanded] = useState(false);
  const [fullOutput, setFullOutput] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function loadFullOutput() {
    if (fullOutput !== null) {
      setExpanded(!expanded);
      return;
    }
    setExpanded(true);
    setLoading(true);
    try {
      const output = await invoke<string>("get_step_output", {
        commandId,
        instanceId,
        pluginName: step.name,
      });
      setFullOutput(output || step.output || "(no output)");
    } catch {
      setFullOutput(step.output || "(no output)");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="step-section">
      <button
        className={`step-section-header${expanded ? " expanded" : ""}`}
        onClick={loadFullOutput}
      >
        <span className="task-expand-icon">{expanded ? "▼" : "▶"}</span>
        <span className="step-name">{step.name}</span>
        <StatusIndicator status={step.status} />
      </button>
      {expanded && (
        <div className="step-section-body">
          {loading ? (
            <div className="drawer-loading"><div className="spinner" /></div>
          ) : (
            <pre className="drawer-output">{fullOutput ?? step.output ?? "(no output)"}</pre>
          )}
        </div>
      )}
    </div>
  );
}

// ── Configure Tab ────────────────────────────────────────────────────────────

function ConfigureTab({ mw, tasks, targets, onNavigate, onTaskClick }: {
  mw: MaintenanceWindow;
  tasks: WindowTask[];
  targets: WindowTarget[];
  onNavigate: Props["onNavigate"];
  onTaskClick: (task: WindowTask) => void;
}) {
  const patchOperation = useMemo(() => {
    if (mw.patch_operation) return mw.patch_operation;
    const ops = tasks.map(t => t.operation).filter(Boolean);
    if (ops.includes("Install")) return "Install";
    if (ops.includes("Scan")) return "Scan";
    return "";
  }, [mw, tasks]);

  return (
    <>
      <div className="info-grid-primary">
        <div className="info-card-lg">
          <span className="info-label">Status</span>
          <span className={`info-badge ${mw.enabled ? "badge-green" : "badge-red"}`}>{mw.enabled ? "Enabled" : "Disabled"}</span>
        </div>
        <div className="info-card-lg">
          <span className="info-label">Operation</span>
          {patchOperation ? (
            <span className={`info-badge ${patchOperation === "Install" ? "badge-blue" : "badge-gray"}`}>{patchOperation}</span>
          ) : (
            <span className="info-value-lg">—</span>
          )}
        </div>
        {mw.next_execution_time && (
          <div className="info-card-lg info-card-accent">
            <span className="info-label">Next Run</span>
            <span className="info-value-lg">{formatNextRun(mw.next_execution_time)}</span>
          </div>
        )}
      </div>
      <div className="info-grid-secondary">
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
      </div>

      <div className="section" style={{ marginTop: 16 }}>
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
                <div className="pipeline-step clickable" onClick={() => onTaskClick(task)}>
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
    </>
  );
}

// ── History Tab ──────────────────────────────────────────────────────────────

function HistoryTab({ windowId, autoExecutionId }: { windowId: string; autoExecutionId?: string }) {
  const [executions, setExecutions] = useState<ExecutionRecord[]>([]);
  const [selectedExec, setSelectedExec] = useState<ExecutionRecord | null>(null);
  const [taskDetails, setTaskDetails] = useState<ExecutionTaskDetail[]>([]);
  const [loadingExecs, setLoadingExecs] = useState(false);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const [delta, setDelta] = useState<ComplianceDelta | null>(null);
  const [deltaOpen, setDeltaOpen] = useState(true);
  const [deltaExpanded, setDeltaExpanded] = useState(false);
  const [drawerInv, setDrawerInv] = useState<TaskInvocation | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerTaskLabel, setDrawerTaskLabel] = useState("");
  const [steps, setSteps] = useState<CommandStep[]>([]);
  const [loadingSteps, setLoadingSteps] = useState(false);
  const [error, setError] = useState("");

  const execColumns = [
    { key: "status", label: "Status", sortable: true, width: "150px", render: (v: string) => <StatusIndicator status={v} /> },
    { key: "start_time", label: "Started", sortable: true },
    { key: "end_time", label: "Ended", sortable: true },
    { key: "window_execution_id", label: "Execution ID", sortable: true },
  ];

  useEffect(() => {
    loadExecs();
  }, [windowId]);

  async function loadExecs() {
    setLoadingExecs(true);
    setSelectedExec(null);
    setTaskDetails([]);
    setError("");
    try {
      const execs = await invoke<ExecutionRecord[]>("list_window_executions_cached", { windowId });
      setExecutions(execs);
      if (autoExecutionId) {
        const match = execs.find(e => e.window_execution_id === autoExecutionId);
        if (match) loadDetail(match);
      }
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoadingExecs(false);
    }
  }

  async function loadDetail(ex: ExecutionRecord) {
    setSelectedExec(ex);
    setDrawerInv(null);
    setDrawerOpen(false);
    setSteps([]);
    setDelta(null);
    setDeltaOpen(true);
    setDeltaExpanded(false);
    setLoadingDetail(true);
    try {
      setTaskDetails(await invoke<ExecutionTaskDetail[]>("list_execution_task_details", {
        executionId: ex.window_execution_id,
      }));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoadingDetail(false);
    }
    invoke<ComplianceDelta>("get_compliance_delta", { executionId: ex.window_execution_id })
      .then(d => setDelta(d))
      .catch(() => setDelta(null));
  }

  async function openInvocation(inv: TaskInvocation, label: string) {
    setDrawerInv(inv);
    setDrawerOpen(true);
    setDrawerTaskLabel(label);
    setSteps([]);
    if (!inv.command_id) {
      setSteps([{ name: "(no command)", status: "Unknown", response_code: -1, output: "No command ID available" }]);
      return;
    }
    setLoadingSteps(true);
    try {
      const result = await invoke<CommandStep[]>("get_command_steps", {
        commandId: inv.command_id,
        instanceId: inv.instance_id,
      });
      setSteps(result.length > 0 ? result : [{ name: "(single step)", status: inv.status, response_code: 0, output: "" }]);
    } catch (e) {
      setSteps([{ name: "Error", status: "Failed", response_code: -1, output: `Failed to load steps: ${e}` }]);
    } finally {
      setLoadingSteps(false);
    }
  }

  const drawerStatus = drawerInv ? <StatusIndicator status={drawerInv.status} /> : undefined;

  if (loadingExecs) {
    return <div className="placeholder"><div className="spinner" /><p>Loading executions...</p></div>;
  }

  return (
    <>
      {error && <div className="error-msg">{error}</div>}
      {executions.length === 0 ? (
        <div className="placeholder"><p>No executions recorded for this window</p></div>
      ) : (
        <div className="section">
          <DataTable
            columns={execColumns}
            rows={executions}
            emptyMessage="No executions found"
            onRowClick={(row) => loadDetail(row as ExecutionRecord)}
            activeRowKey={selectedExec?.window_execution_id}
            rowKey="window_execution_id"
          />
        </div>
      )}

      {selectedExec && delta && delta.patches_installed > 0 && (
        <div className="compliance-delta-banner">
          <button
            className={`delta-section-header${deltaOpen ? " expanded" : ""}`}
            onClick={() => setDeltaOpen(!deltaOpen)}
          >
            <span className="task-expand-icon">{deltaOpen ? "▼" : "▶"}</span>
            <span className="delta-title">Compliance Delta</span>
            <span className="delta-subtitle">
              {delta.patches_installed} patch{delta.patches_installed !== 1 ? "es" : ""} installed across {delta.total_instances} instance{delta.total_instances !== 1 ? "s" : ""}
            </span>
          </button>
          {deltaOpen && (
            <div className="delta-body">
              <div className="delta-cards">
                <div className="delta-card">
                  <div className="delta-card-label">Before <span className="delta-card-sublabel">(missing)</span></div>
                  <div className="delta-card-val delta-missing">{delta.before_missing}</div>
                </div>
                <div className="delta-arrow">→</div>
                <div className="delta-card">
                  <div className="delta-card-label">After <span className="delta-card-sublabel">(missing)</span></div>
                  <div className="delta-card-val delta-installed">{delta.after_missing}</div>
                </div>
                <div className="delta-card delta-card-highlight">
                  <div className="delta-card-label">Installed</div>
                  <div className="delta-card-val delta-installed">+{delta.patches_installed}</div>
                </div>
              </div>
              {delta.instance_deltas.length > 0 && (
                <button className="delta-expand-btn" onClick={() => setDeltaExpanded(!deltaExpanded)}>
                  {deltaExpanded ? "▼" : "▶"} Per-instance breakdown
                </button>
              )}
              {deltaExpanded && (
                <table className="delta-table">
                  <thead>
                    <tr>
                      <th>Instance</th>
                      <th>Before</th>
                      <th>After</th>
                      <th>Installed</th>
                    </tr>
                  </thead>
                  <tbody>
                    {delta.instance_deltas.map(d => (
                      <tr key={d.instance_id}>
                        <td className="delta-instance-name">{d.instance_name || d.instance_id}</td>
                        <td className="delta-missing">{d.before_missing} missing</td>
                        <td className={d.after_missing > 0 ? "delta-missing" : ""}>{d.after_missing} missing</td>
                        <td className={d.patches_installed > 0 ? "delta-installed" : ""}>
                          {d.patches_installed > 0 ? `+${d.patches_installed}` : "0"}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          )}
        </div>
      )}

      {selectedExec && delta && delta.patches_installed === 0 && delta.total_instances > 0 && (
        <div className="compliance-delta-banner delta-empty">
          <span className="delta-title">No patches installed</span>
          <span className="delta-subtitle">This execution did not install any patches (scan-only or no applicable patches)</span>
        </div>
      )}

      {selectedExec && (
        <div className="section">
          {loadingDetail ? (
            <div className="placeholder"><div className="spinner" /><p>Loading task details...</p></div>
          ) : taskDetails.length === 0 ? (
            <div className="placeholder"><p>No task data available — this execution may not have been synced yet</p></div>
          ) : (
            <div className="task-accordion">
              {taskDetails.map((task) => (
                <TaskSection
                  key={task.task_execution_id}
                  task={task}
                  onInvocationClick={(inv) => openInvocation(inv, task.task_label)}
                />
              ))}
            </div>
          )}
        </div>
      )}

      <DrawerPanel
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        title={drawerInv?.instance_id ?? ""}
        subtitle={drawerTaskLabel}
        statusBadge={drawerStatus}
      >
        <div className="drawer-meta-grid">
          <span className="drawer-meta-key">Document</span>
          <span className="drawer-meta-val">{drawerInv?.document_name || "—"}</span>
          <span className="drawer-meta-key">Command ID</span>
          <span className="drawer-meta-val mono">{drawerInv?.command_id || "—"}</span>
          <span className="drawer-meta-key">Started</span>
          <span className="drawer-meta-val">{drawerInv?.start_time}</span>
          <span className="drawer-meta-key">Ended</span>
          <span className="drawer-meta-val">{drawerInv?.end_time ?? "—"}</span>
          {drawerInv?.status_detail && (
            <>
              <span className="drawer-meta-key">Detail</span>
              <span className="drawer-meta-val">{drawerInv.status_detail}</span>
            </>
          )}
        </div>
        <div className="drawer-output-label">Steps</div>
        {loadingSteps ? (
          <div className="drawer-loading"><div className="spinner" /></div>
        ) : (
          <div className="step-sections">
            {steps.map((step, i) => (
              <StepSection
                key={step.name + i}
                step={step}
                commandId={drawerInv?.command_id ?? ""}
                instanceId={drawerInv?.instance_id ?? ""}
              />
            ))}
          </div>
        )}
      </DrawerPanel>
    </>
  );
}

// ── Live Tab ─────────────────────────────────────────────────────────────────

function LiveTab({ windowId, connected, demoMode }: {
  windowId: string;
  connected: boolean;
  demoMode: boolean;
}) {
  const [monitoring, setMonitoring] = useState(false);
  const [status, setStatus] = useState<PatchRunStatus | null>(null);
  const [error, setError] = useState("");
  const [drawerInst, setDrawerInst] = useState<InstancePatchStatus | null>(null);
  const [cmdOutput, setCmdOutput] = useState<string | null>(null);
  const [loadingOutput, setLoadingOutput] = useState(false);
  const outputRef = useRef<HTMLPreElement>(null);

  useEffect(() => {
    const unlisten = listen<PatchRunStatus>("patch-run-status", (data) => {
      setStatus(data);
      setDrawerInst(prev => {
        if (!prev) return prev;
        const updated = data.instance_statuses.find(i => i.instance_id === prev.instance_id);
        return updated ?? prev;
      });
    });
    return () => { unlisten.then(fn => fn()); };
  }, []);

  useEffect(() => {
    if (outputRef.current) outputRef.current.scrollTop = outputRef.current.scrollHeight;
  }, [cmdOutput]);

  // Stop monitoring when switching away from this window
  useEffect(() => {
    return () => {
      if (monitoring) {
        invoke("stop_patch_monitor").catch(() => {});
      }
    };
  }, [monitoring]);

  async function startMonitor() {
    setError("");
    setStatus(null);
    setDrawerInst(null);
    setCmdOutput(null);
    try {
      await invoke("start_patch_monitor", { windowId });
      setMonitoring(true);
    } catch (e) {
      setError(`${e}`);
    }
  }

  async function stopMonitor() {
    try {
      await invoke("stop_patch_monitor");
      setMonitoring(false);
    } catch (e) {
      setError(`${e}`);
    }
  }

  async function openInst(inst: InstancePatchStatus) {
    setDrawerInst(inst);
    if (demoMode) { setCmdOutput(demoOutput(inst)); return; }
    const match = inst.detail.match(/cmd-[0-9a-f]+/i);
    if (!match) { setCmdOutput(inst.detail || "(no output)"); return; }
    setLoadingOutput(true);
    setCmdOutput(null);
    try {
      setCmdOutput(await invoke<string>("get_command_output", { commandId: match[0], instanceId: inst.instance_id }));
    } catch (e) {
      setCmdOutput(`(failed to load output: ${e})`);
    } finally {
      setLoadingOutput(false);
    }
  }

  const drawerStatus = drawerInst ? <StatusIndicator status={drawerInst.status} /> : undefined;

  return (
    <>
      {error && <div className="error-msg">{error}</div>}
      <div className="controls" style={{ marginBottom: 16 }}>
        {monitoring ? (
          <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
            <div className="live-indicator">
              <span className="pulse" />
              <span>LIVE</span>
            </div>
            <button className="btn-danger" onClick={stopMonitor}>Stop Monitoring</button>
          </div>
        ) : (
          <button className="btn-primary" onClick={startMonitor} disabled={!connected && !demoMode}>
            Start Monitoring
          </button>
        )}
      </div>

      {status ? (
        <>
          <div className="status-panel">
            <div className="status-header">
              <StatusIndicator status={status.state} />
              <span className="status-time">{status.timestamp}</span>
            </div>
            {status.message && <p className="status-message">{status.message}</p>}
          </div>
          {status.instance_statuses.length > 0 && (
            <div className="instance-grid" style={{ marginTop: 16 }}>
              {status.instance_statuses.map((inst, idx) => (
                <div
                  key={`${inst.instance_id}-${idx}`}
                  className={`instance-card clickable${drawerInst?.instance_id === inst.instance_id ? " selected" : ""}`}
                  onClick={() => openInst(inst)}
                >
                  <div className="inst-header">
                    <span className="inst-name">{inst.instance_name || inst.instance_id}</span>
                    <StatusIndicator status={inst.status} />
                  </div>
                  {inst.detail && <div className="inst-detail">{inst.detail}</div>}
                </div>
              ))}
            </div>
          )}
        </>
      ) : monitoring ? (
        <div className="placeholder"><div className="spinner" /><p>Waiting for execution data...</p></div>
      ) : (
        <div className="placeholder">
          <p>Start monitoring to see live patch run status for this window.</p>
        </div>
      )}

      <DrawerPanel
        open={!!drawerInst}
        onClose={() => setDrawerInst(null)}
        title={drawerInst?.instance_name || drawerInst?.instance_id || ""}
        subtitle={drawerInst?.instance_name ? drawerInst.instance_id : undefined}
        statusBadge={drawerStatus}
      >
        <div className="drawer-output-label">Output</div>
        {loadingOutput ? (
          <div className="drawer-loading"><div className="spinner" /></div>
        ) : (
          <pre className="drawer-output" ref={outputRef}>
            {cmdOutput ?? "(no output)"}
          </pre>
        )}
      </DrawerPanel>
    </>
  );
}

// ── Main Component ───────────────────────────────────────────────────────────

export default function MaintenanceWindows({ connected = false, demoMode = false, onNavigate, autoSelectWindowId, autoStartMonitorWindowId, autoTab, autoExecutionId }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["windows", "executions"]);
  const [windows, setWindows] = useState<MaintenanceWindow[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState<string>("all");
  const [search, setSearch] = useState("");
  const [selectedWindowId, setSelectedWindowId] = useState<string>(autoSelectWindowId || "");
  const [detailTab, setDetailTab] = useState<DetailTab>("configure");

  // Detail data (loaded when a window is selected)
  const [tasks, setTasks] = useState<WindowTask[]>([]);
  const [targets, setTargets] = useState<WindowTarget[]>([]);
  const [loadingDetail, setLoadingDetail] = useState(false);

  // Task drawer (Configure tab)
  const [drawerTask, setDrawerTask] = useState<WindowTask | null>(null);
  const [taskParams, setTaskParams] = useState<Record<string, string[]> | null>(null);
  const [loadingParams, setLoadingParams] = useState(false);
  const [docContent, setDocContent] = useState<string | null>(null);

  useEffect(() => {
    if (connected || demoMode) load();
  }, [connected, demoMode, syncGen]);

  // Auto-select window and switch to live tab when navigated from global banner
  useEffect(() => {
    if (autoStartMonitorWindowId && windows.length > 0) {
      setSelectedWindowId(autoStartMonitorWindowId);
      setDetailTab("live");
    }
  }, [autoStartMonitorWindowId, windows]);

  // Auto-select window when navigated from calendar, dashboard, search, etc.
  useEffect(() => {
    if (autoSelectWindowId && windows.length > 0) {
      setSelectedWindowId(autoSelectWindowId);
      if (autoTab === "history" || autoTab === "configure" || autoTab === "live") {
        setDetailTab(autoTab);
      }
    }
  }, [autoSelectWindowId, autoTab, windows]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setWindows(await invoke<MaintenanceWindow[]>("list_maintenance_windows_cached"));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  // Load detail data when a window is selected
  useEffect(() => {
    if (!selectedWindowId) return;
    loadDetail(selectedWindowId);
  }, [selectedWindowId]);

  async function loadDetail(windowId: string) {
    setLoadingDetail(true);
    try {
      const [t, tgt] = await Promise.all([
        invoke<WindowTask[]>("list_window_tasks_cached", { windowId }),
        invoke<WindowTarget[]>("list_window_targets_cached", { windowId }),
      ]);
      setTasks(t);
      setTargets(tgt);
    } catch {
      setTasks([]);
      setTargets([]);
    } finally {
      setLoadingDetail(false);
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

  function selectWindow(windowId: string) {
    setSelectedWindowId(windowId);
    setDetailTab("configure");
    setDrawerTask(null);
  }

  const filtered = useMemo(() => {
    let result = windows;
    if (filter !== "all") result = result.filter(w => (w.patch_operation || "") === filter);
    if (search.trim()) {
      const q = search.trim().toLowerCase();
      result = result.filter(w =>
        w.name.toLowerCase().includes(q) ||
        w.window_id.toLowerCase().includes(q) ||
        w.schedule.toLowerCase().includes(q)
      );
    }
    return result;
  }, [windows, filter, search]);

  const installCount = useMemo(() => windows.filter(w => w.patch_operation === "Install").length, [windows]);
  const scanCount = useMemo(() => windows.filter(w => w.patch_operation === "Scan").length, [windows]);
  const otherCount = useMemo(() => windows.filter(w => !w.patch_operation).length, [windows]);

  const selectedWindow = windows.find(w => w.window_id === selectedWindowId) ?? null;

  return (
    <div className="page mw-page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Maintenance Windows</h2>
          <InfoSheet title="Maintenance Windows">
            <h4>What is this page?</h4>
            <p>Lists all SSM Maintenance Windows in your account. Select a window to view its configuration, execution history, and live monitoring.</p>
            <h4>Tabs</h4>
            <ul>
              <li><strong>Configure</strong> — Schedule, targets, and task pipeline for the selected window</li>
              <li><strong>History</strong> — Past executions with per-instance results and compliance delta</li>
              <li><strong>Live</strong> — Real-time monitoring of an active patch run</li>
            </ul>
            <h4>Window types</h4>
            <ul>
              <li><strong>Install windows</strong> — Run <code>AWS-RunPatchBaseline</code> with Operation=Install to apply patches</li>
              <li><strong>Scan-only windows</strong> — Run the same document with Operation=Scan to evaluate compliance without installing</li>
            </ul>
          </InfoSheet>
          <div className="page-sync-status">
            {lastUpdated && <span className="sync-age">Updated {lastUpdated}</span>}
            <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
            </button>
          </div>
        </div>
      </div>
      {error && <div className="error-msg">{error}</div>}

      <div className="mw-layout">
        {/* ── Left: Window List ── */}
        <div className="mw-list-panel">
          <div className="mw-search-wrap">
            <svg className="mw-search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
            </svg>
            <input
              className="mw-search"
              type="text"
              placeholder="Filter windows..."
              value={search}
              onChange={e => setSearch(e.target.value)}
              autoComplete="off"
              spellCheck={false}
            />
          </div>
          <div className="filter-bar" style={{ marginBottom: 8 }}>
            <button className={`filter-btn${filter === "all" ? " active" : ""}`} onClick={() => setFilter("all")}>
              All ({windows.length})
            </button>
            {installCount > 0 && (
              <button className={`filter-btn${filter === "Install" ? " active" : ""}`} onClick={() => setFilter("Install")}>
                Install ({installCount})
              </button>
            )}
            {scanCount > 0 && (
              <button className={`filter-btn${filter === "Scan" ? " active" : ""}`} onClick={() => setFilter("Scan")}>
                Scan ({scanCount})
              </button>
            )}
            {otherCount > 0 && (
              <button className={`filter-btn${filter === "" ? " active" : ""}`} onClick={() => setFilter("")}>
                Other ({otherCount})
              </button>
            )}
          </div>
          {loading && windows.length === 0 ? (
            <div className="placeholder"><div className="spinner" /><p>Loading...</p></div>
          ) : filtered.length === 0 ? (
            <div className="placeholder"><p>No maintenance windows found</p></div>
          ) : (
            <div className="mw-window-list">
              {filtered.map(w => (
                <button
                  key={w.window_id}
                  className={`mw-window-card${w.window_id === selectedWindowId ? " selected" : ""}${!w.enabled ? " mw-disabled" : ""}`}
                  onClick={() => selectWindow(w.window_id)}
                >
                  <div className="mw-card-top">
                    <span className="mw-card-name">{w.name}</span>
                    {w.patch_operation && (
                      <span className={`mw-card-op-badge${w.patch_operation === "Install" ? " install" : " scan"}`}>
                        {w.patch_operation}
                      </span>
                    )}
                  </div>
                  <div className="mw-card-meta">
                    <div className="mw-card-meta-item">
                      <span className="mw-card-meta-label">Schedule</span>
                      <span className="mw-card-meta-value">{w.schedule}</span>
                    </div>
                    <div className="mw-card-meta-item">
                      <span className="mw-card-meta-label">Duration</span>
                      <span className="mw-card-meta-value">{w.duration_hours}h</span>
                    </div>
                  </div>
                  {w.next_execution_time && (
                    <div className="mw-card-next">
                      <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
                      Next: {formatNextRun(w.next_execution_time)}
                    </div>
                  )}
                </button>
              ))}
            </div>
          )}
        </div>

        {/* ── Right: Detail Panel ── */}
        <div className="mw-detail-panel">
          {!selectedWindow ? (
            <div className="placeholder" style={{ marginTop: 60 }}>
              <p>Select a maintenance window to view details</p>
            </div>
          ) : loadingDetail && tasks.length === 0 ? (
            <div className="placeholder"><div className="spinner" /><p>Loading details...</p></div>
          ) : (
            <>
              <div className="mw-detail-header">
                <h3>{selectedWindow.name}</h3>
              </div>
              <div className="mw-detail-tabs">
                <button className={`mw-tab${detailTab === "configure" ? " active" : ""}`} onClick={() => setDetailTab("configure")}>Configure</button>
                <button className={`mw-tab${detailTab === "history" ? " active" : ""}`} onClick={() => setDetailTab("history")}>History</button>
                <button className={`mw-tab${detailTab === "live" ? " active" : ""}`} onClick={() => setDetailTab("live")}>Live</button>
              </div>
              <div className="mw-detail-body">
                {detailTab === "configure" && (
                  <ConfigureTab
                    mw={selectedWindow}
                    tasks={tasks}
                    targets={targets}
                    onNavigate={onNavigate}
                    onTaskClick={openTaskDrawer}
                  />
                )}
                {detailTab === "history" && (
                  <HistoryTab windowId={selectedWindowId} autoExecutionId={autoExecutionId} />
                )}
                {detailTab === "live" && (
                  <LiveTab
                    windowId={selectedWindowId}
                    connected={connected}
                    demoMode={demoMode}
                  />
                )}
              </div>
            </>
          )}
        </div>
      </div>

      {/* Task drawer (Configure tab) */}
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
