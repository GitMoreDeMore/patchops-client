import { useState, useEffect } from "react";
import { invoke } from "../wails";
import type { MaintenanceWindow, ExecutionRecord, ExecutionTaskDetail, TaskInvocation, CommandStep, ComplianceDelta } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import Dropdown from "../components/Dropdown";
import DrawerPanel from "../components/DrawerPanel";
import StatusIndicator from "../components/StatusIndicator";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  defaultWindowId?: string;
  defaultExecutionId?: string;
}

const renderStatus = (v: string) => <StatusIndicator status={v} />;

const execColumns = [
  { key: "status", label: "Status", sortable: true, width: "150px", render: renderStatus },
  { key: "start_time", label: "Started", sortable: true },
  { key: "end_time", label: "Ended", sortable: true },
  { key: "window_execution_id", label: "Execution ID", sortable: true },
];

const invocationColumns = [
  { key: "display_instance", label: "Instance", sortable: true, filterable: true },
  { key: "status", label: "Status", sortable: true, filterable: true, width: "150px", render: renderStatus },
  { key: "status_detail", label: "Detail", sortable: true, filterable: true },
  { key: "start_time", label: "Started", sortable: true, filterable: true },
];


export default function ExecutionHistory({ connected = false, defaultWindowId = "", defaultExecutionId = "" }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["windows", "executions"]);
  const [windows, setWindows] = useState<MaintenanceWindow[]>([]);
  const [selectedWindowId, setSelectedWindowId] = useState("");
  const [executions, setExecutions] = useState<ExecutionRecord[]>([]);
  const [taskDetails, setTaskDetails] = useState<ExecutionTaskDetail[]>([]);
  const [selectedExecution, setSelectedExecution] = useState<ExecutionRecord | null>(null);
  const [drawerInv, setDrawerInv] = useState<TaskInvocation | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerTaskLabel, setDrawerTaskLabel] = useState("");
  const [steps, setSteps] = useState<CommandStep[]>([]);
  const [loadingSteps, setLoadingSteps] = useState(false);
  const [loading, setLoading] = useState(false);
  const [loadingExecs, setLoadingExecs] = useState(false);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const [delta, setDelta] = useState<ComplianceDelta | null>(null);
  const [deltaOpen, setDeltaOpen] = useState(true);
  const [deltaExpanded, setDeltaExpanded] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (connected) loadWindows();
  }, [connected, syncGen]);

  useEffect(() => {
    if (defaultWindowId) loadExecutions(defaultWindowId, defaultExecutionId);
  }, [defaultWindowId, defaultExecutionId]);

  async function loadWindows() {
    setLoading(true);
    try {
      setWindows(await invoke<MaintenanceWindow[]>("list_maintenance_windows_cached"));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  async function loadExecutions(windowId: string, autoSelectExecId?: string) {
    setSelectedWindowId(windowId);
    setSelectedExecution(null);
    setTaskDetails([]);
    setDrawerInv(null);
    setDrawerOpen(false);
    setSteps([]);
    setLoadingExecs(true);
    setError("");
    try {
      const execs = await invoke<ExecutionRecord[]>("list_window_executions_cached", { windowId });
      setExecutions(execs);
      if (autoSelectExecId) {
        const match = execs.find(e => e.window_execution_id === autoSelectExecId);
        if (match) loadDetail(match);
      }
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoadingExecs(false);
    }
  }

  async function loadDetail(ex: ExecutionRecord) {
    setSelectedExecution(ex);
    setDrawerInv(null);
    setDrawerOpen(false);
    setSteps([]);
    setDelta(null);
    setDeltaOpen(true);
    setDeltaExpanded(false);
    setLoadingDetail(true);
    try {
      const details = await invoke<ExecutionTaskDetail[]>("list_execution_task_details", {
        executionId: ex.window_execution_id,
      });
      setTaskDetails(details);
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoadingDetail(false);
    }
    // Fetch compliance delta in parallel
    invoke<ComplianceDelta>("get_compliance_delta", { executionId: ex.window_execution_id })
      .then(d => setDelta(d))
      .catch(() => setDelta(null));
  }

  async function openInvocation(inv: TaskInvocation, taskLabel: string) {
    setDrawerInv(inv);
    setDrawerOpen(true);
    setDrawerTaskLabel(taskLabel);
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

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Execution History</h2>
          <InfoSheet title="Execution History">
            <h4>What is this page?</h4>
            <p>Shows past and in-progress maintenance window executions. Each execution represents one scheduled run of a maintenance window.</p>
            <h4>Task hierarchy</h4>
            <p>Each execution runs one or more tasks in priority order. Task names and priorities come directly from your maintenance window configuration in AWS. Click an execution to expand its tasks and see per-instance results.</p>
            <h4>Viewing output</h4>
            <p>Click any instance row within a task to open the output drawer. Multi-step commands (like PatchBaselineWithHooks) show each step individually with expandable output.</p>
            <h4>AWS Resources</h4>
            <p>Data from <code>DescribeMaintenanceWindowExecutionTasks</code>, <code>DescribeMaintenanceWindowExecutionTaskInvocations</code>, and <code>ListCommandInvocations</code>.</p>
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
      <div className="window-picker">
        <label className="picker-label">Maintenance Window</label>
        <Dropdown
          options={windows.map(w => ({ value: w.window_id, label: `${w.name} (${w.window_id})` }))}
          value={selectedWindowId}
          placeholder="Select a window..."
          onchange={loadExecutions}
        />
      </div>
      {loadingExecs ? (
        <div className="placeholder"><div className="spinner" /><p>Loading executions...</p></div>
      ) : selectedWindowId && executions.length > 0 ? (
        <div className="section">
          <h3>Executions</h3>
          <DataTable
            columns={execColumns}
            rows={executions}
            emptyMessage="No executions found"
            onRowClick={(row) => loadDetail(row as ExecutionRecord)}
            activeRowKey={selectedExecution?.window_execution_id}
            rowKey="window_execution_id"
          />
        </div>
      ) : selectedWindowId ? (
        <div className="placeholder"><p>No executions found for this window</p></div>
      ) : null}

      {selectedExecution && delta && delta.patches_installed > 0 && (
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
                  <div className="delta-card-label">Before</div>
                  <div className="delta-card-val delta-missing">{delta.before_missing} missing</div>
                </div>
                <div className="delta-arrow">→</div>
                <div className="delta-card">
                  <div className="delta-card-label">After</div>
                  <div className="delta-card-val delta-installed">{delta.after_missing} missing</div>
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

      {selectedExecution && delta && delta.patches_installed === 0 && delta.total_instances > 0 && (
        <div className="compliance-delta-banner delta-empty">
          <span className="delta-title">No patches installed</span>
          <span className="delta-subtitle">This execution did not install any patches (scan-only or no applicable patches)</span>
        </div>
      )}

      {selectedExecution && (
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
    </div>
  );
}


function TaskSection({ task, onInvocationClick }: {
  task: ExecutionTaskDetail;
  onInvocationClick: (inv: TaskInvocation) => void;
}) {
  const [expanded, setExpanded] = useState(true);
  const docName = task.task_arn.split(":document/").pop() || task.task_arn;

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
      // Fall back to truncated output from discovery call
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
