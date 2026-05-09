import { useState, useEffect, useCallback, useMemo } from "react";
import { invoke, listen } from "../wails";
import type { InstanceDetail, PatchHistoryRecord, CommandStep, InventoryApplication, TabId } from "../types";
import { useSyncRefresh, formatRelativeTime } from "../useSyncRefresh";
import ComplianceBadge from "../components/ComplianceBadge";
import StatusIndicator from "../components/StatusIndicator";
import DataTable from "../components/DataTable";
import DrawerPanel from "../components/DrawerPanel";
import InfoSheet from "../components/InfoSheet";

interface Props {
  instanceId: string;
  onNavigate?: (tab: TabId, context?: any) => void;
}

const renderStatus = (v: string) => <StatusIndicator status={v} />;

const patchColumns = [
  { key: "title", label: "Title", sortable: true, filterable: true },
  { key: "kb_id", label: "KB / Package", sortable: true, filterable: true, width: "120px" },
  { key: "classification", label: "Classification", sortable: true, filterable: true, width: "140px" },
  { key: "severity", label: "Severity", sortable: true, filterable: true, width: "100px" },
  { key: "status", label: "Status", sortable: true, filterable: true, width: "130px", render: renderStatus },
  { key: "cve_ids", label: "CVEs", sortable: true, filterable: true, width: "140px" },
  { key: "installed_time", label: "Installed", sortable: true, filterable: true, width: "180px" },
];

const taskColumns = [
  { key: "task_label", label: "Task", sortable: true, filterable: true },
  { key: "status", label: "Status", sortable: true, filterable: true, width: "140px", render: renderStatus },
  { key: "document_name", label: "Document", sortable: true, filterable: true },
  { key: "start_time", label: "Started", sortable: true, filterable: true, width: "180px" },
];

interface ExecutionGroup {
  execution_id: string;
  window_name: string;
  window_id: string;
  start_time: string;
  status: string;
  operation: string;
  records: PatchHistoryRecord[];
}


export default function ServerDetail({ instanceId, onNavigate }: Props) {
  const { syncGen, lastUpdated } = useSyncRefresh(["instances", "patches", "compliance"]);
  const [refreshing, setRefreshing] = useState(false);
  const [detail, setDetail] = useState<InstanceDetail | null>(null);
  const [history, setHistory] = useState<PatchHistoryRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [loadingHistory, setLoadingHistory] = useState(false);
  const [error, setError] = useState("");
  const [drawerRec, setDrawerRec] = useState<PatchHistoryRecord | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [steps, setSteps] = useState<CommandStep[]>([]);
  const [loadingSteps, setLoadingSteps] = useState(false);
  const [operationFilter, setOperationFilter] = useState<string>("all");
  const [historyCollapsed, setHistoryCollapsed] = useState(() => localStorage.getItem("patchops:history-collapsed") === "1");
  const [appsCollapsed, setAppsCollapsed] = useState(() => localStorage.getItem("patchops:apps-collapsed") === "1");
  const [applications, setApplications] = useState<InventoryApplication[]>([]);
  const [loadingApps, setLoadingApps] = useState(false);
  const [instanceUpdatedAt, setInstanceUpdatedAt] = useState("");
  const [instanceLastUpdated, setInstanceLastUpdated] = useState("");

  useEffect(() => {
    if (!instanceUpdatedAt) return;
    setInstanceLastUpdated(formatRelativeTime(instanceUpdatedAt));
    const timer = setInterval(() => setInstanceLastUpdated(formatRelativeTime(instanceUpdatedAt)), 30000);
    return () => clearInterval(timer);
  }, [instanceUpdatedAt]);

  const displayLastUpdated = instanceLastUpdated || lastUpdated;

  // Listen for per-instance sync completion
  useEffect(() => {
    let unlisten: (() => void) | null = null;
    listen<{ state?: string; synced?: string[]; last_synced?: string }>("sync-status", (data) => {
      if (data?.state === "done" && data.synced?.includes("instance:" + instanceId)) {
        setRefreshing(false);
        if (data.last_synced) setInstanceUpdatedAt(data.last_synced);
        loadDetail();
      }
    }).then((fn) => { unlisten = fn; });
    return () => { unlisten?.(); };
  }, [instanceId]);

  const refresh = useCallback(() => {
    setRefreshing(true);
    invoke("SyncInstance", { instanceID: instanceId }).catch(() => setRefreshing(false));
  }, [instanceId]);

  useEffect(() => {
    if (instanceId) {
      loadDetail();
      loadHistory();
      loadApplications();
    }
  }, [instanceId, syncGen]);

  async function loadDetail() {
    setLoading(true);
    setError("");
    try {
      setDetail(await invoke<InstanceDetail>("get_instance_detail_cached", { instanceId }));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  async function loadHistory() {
    setLoadingHistory(true);
    try {
      setHistory(await invoke<PatchHistoryRecord[]>("get_instance_patch_history", { instanceId }));
    } catch {
      // History is best-effort — don't block the page on failure
    } finally {
      setLoadingHistory(false);
    }
  }

  async function loadApplications() {
    setLoadingApps(true);
    try {
      setApplications(await invoke<InventoryApplication[]>("get_instance_applications_cached", { instanceId }));
    } catch {
      setApplications([]);
    } finally {
      setLoadingApps(false);
    }
  }

  // Group history records by execution_id
  const executionGroups = useMemo((): ExecutionGroup[] => {
    const map = new Map<string, ExecutionGroup>();
    for (const rec of history) {
      const key = rec.execution_id || rec.invocation_id;
      if (!map.has(key)) {
        map.set(key, {
          execution_id: rec.execution_id,
          window_name: rec.window_name,
          window_id: rec.window_id,
          start_time: rec.start_time,
          status: rec.status,
          operation: "",
          records: [],
        });
      }
      map.get(key)!.records.push(rec);
    }
    // Sort records within each group by priority and derive status/operation
    for (const group of map.values()) {
      group.records.sort((a, b) => a.priority - b.priority);
      const hasFailure = group.records.some(r => r.status === "Failed" || r.status === "FAILED");
      if (hasFailure) group.status = "FAILED";
      else if (group.records.every(r => r.status === "Success" || r.status === "SUCCESS")) {
        group.status = "SUCCESS";
      }
      // Derive operation from records (Install takes precedence over Scan)
      const ops = new Set(group.records.map(r => r.operation).filter(Boolean));
      if (ops.has("Install")) group.operation = "Install";
      else if (ops.has("Scan")) group.operation = "Scan";
    }
    return Array.from(map.values());
  }, [history]);

  const filteredGroups = useMemo(() => {
    if (operationFilter === "all") return executionGroups;
    return executionGroups.filter(g => g.operation === operationFilter);
  }, [executionGroups, operationFilter]);

  const installCount = useMemo(() => executionGroups.filter(g => g.operation === "Install").length, [executionGroups]);
  const scanCount = useMemo(() => executionGroups.filter(g => g.operation === "Scan").length, [executionGroups]);
  const otherCount = useMemo(() => executionGroups.filter(g => !g.operation).length, [executionGroups]);

  async function openRecord(rec: PatchHistoryRecord) {
    setDrawerRec(rec);
    setDrawerOpen(true);
    setSteps([]);

    const commandId = rec.command_id || (() => {
      const colonIdx = rec.invocation_id.indexOf(":");
      return colonIdx >= 0 ? rec.invocation_id.substring(0, colonIdx) : "";
    })();

    if (!commandId) {
      setSteps([{ name: "(no command)", status: "Unknown", response_code: -1, output: "No command ID available" }]);
      return;
    }

    setLoadingSteps(true);
    try {
      const result = await invoke<CommandStep[]>("get_command_steps", {
        commandId,
        instanceId,
      });
      setSteps(result.length > 0 ? result : [{ name: "(single step)", status: rec.status, response_code: 0, output: "" }]);
    } catch (e) {
      setSteps([{ name: "Error", status: "Failed", response_code: -1, output: `Failed to load steps: ${e}` }]);
    } finally {
      setLoadingSteps(false);
    }
  }

  const drawerStatus = drawerRec ? <StatusIndicator status={drawerRec.status} /> : undefined;

  if (loading && !detail) return (
    <div className="page">
      <div className="placeholder"><div className="spinner" /><p>Loading instance details...</p></div>
    </div>
  );

  if (error) return (
    <div className="page">
      <div className="error-section">
        <p className="error-msg">{error}</p>
        <button className="btn-secondary" onClick={loadDetail}>Retry</button>
      </div>
    </div>
  );

  if (!detail) return null;

  return (
    <div className="page">
      <div className="page-header instance-header">
        <div className="page-title-row">
          <h2>{detail.name || detail.instance_id}</h2>
          <InfoSheet title="Server Detail">
            <h4>What is this page?</h4>
            <p>A deep-dive into a single EC2 instance — its identity, SSM agent health, patch compliance state, individual patches, and the execution history of maintenance windows that have targeted it.</p>

            <h4>How SSM patching works</h4>
            <p>AWS Systems Manager Patch Manager evaluates each managed instance against a <strong>patch baseline</strong> — a set of rules defining which patches are approved, auto-approved after a delay, or rejected. When a maintenance window runs, it executes an SSM document (typically <code>AWS-RunPatchBaseline</code>) that:</p>
            <ol>
              <li><strong>Scans</strong> the instance to compare installed packages against the baseline</li>
              <li><strong>Installs</strong> any missing approved patches (if the operation is set to Install)</li>
              <li>Reports results back to SSM as <strong>compliance data</strong></li>
            </ol>
            <p>An instance is <strong>Compliant</strong> when it has zero missing and zero failed patches. <strong>Non-Compliant</strong> means patches are missing or failed to install. <strong>Unmanaged</strong> means the instance has no SSM agent reporting — it exists in EC2 but is invisible to Patch Manager.</p>

            <h4>Page sections</h4>
            <ul>
              <li><strong>Instance info</strong> — EC2 metadata (ID, type, state, IP) and SSM agent details (version, baseline assignment). A missing SSM Agent version indicates the instance is unmanaged.</li>
              <li><strong>Patch summary</strong> — Installed, Missing, and Failed counts from the most recent scan against this instance's assigned baseline</li>
              <li><strong>Execution History</strong> — Every maintenance window execution that targeted this instance, grouped by execution ID. Expand a task to see the SSM command invocation, and click an instance row to open the output drawer with step-by-step command output.</li>
              <li><strong>Patches</strong> — The full list of patches evaluated during the last scan: title, KB/package ID, classification, severity, CVEs, and current status (Installed, Missing, Failed, etc.)</li>
            </ul>

            <h4>Refresh behavior</h4>
            <p>The refresh button fetches data for <strong>this instance only</strong>, not the entire fleet. It makes three targeted API calls:</p>
            <ul>
              <li><code>EC2:DescribeInstances</code> — updates state, IP, and metadata</li>
              <li><code>SSM:DescribeInstancePatchStates</code> — updates compliance summary</li>
              <li><code>SSM:DescribeInstancePatches</code> — updates the individual patch list</li>
            </ul>
            <p>Execution history is refreshed during bulk sync only, as it requires querying each maintenance window.</p>

            <h4>Tips</h4>
            <ul>
              <li>If SSM Agent shows "N/A", the instance is not registered with Systems Manager — install or restart the SSM agent</li>
              <li>A stale last-scan time may mean the scan maintenance window is disabled or misconfigured</li>
              <li>Use the filter pills on Execution History to switch between Install, Scan, and other operation types</li>
              <li>Click the baseline name to navigate to the full baseline detail with approval rules and patch groups</li>
            </ul>
          </InfoSheet>
          <div className="page-sync-status">
            {displayLastUpdated && <span className="sync-age">Updated {displayLastUpdated}</span>}
            <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
            </button>
          </div>
          <ComplianceBadge status={detail.compliance_status} />
        </div>
      </div>
      <div className="info-grid">
        <div className="info-item">
          <span className="info-label">Instance ID</span>
          <span className="info-value mono">{detail.instance_id}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Platform Type</span>
          <span className="info-value">{detail.platform}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Operating System</span>
          <span className="info-value">{detail.operating_system || "N/A"}</span>
        </div>
        <div className="info-item">
          <span className="info-label">OS Version</span>
          <span className="info-value mono">{detail.platform_version || "N/A"}</span>
        </div>
        <div className="info-item">
          <span className="info-label">State</span>
          <span className={`info-value state-badge${detail.state === "running" ? " running" : detail.state === "stopped" ? " stopped" : ""}`}>
            {detail.state || "N/A"}
          </span>
        </div>
        <div className="info-item">
          <span className="info-label">Instance Type</span>
          <span className="info-value mono">{detail.instance_type || "N/A"}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Private IP</span>
          <span className="info-value mono">{detail.ip_address}</span>
        </div>
        <div className="info-item">
          <span className="info-label">Baseline</span>
          <span className="info-value">
            {detail.baseline_id ? (
              <button
                className="link-btn"
                onClick={() => onNavigate?.("baseline-detail", { baselineId: detail.baseline_id, baselineName: detail.baseline_name })}
              >
                {detail.baseline_name || detail.baseline_id}
              </button>
            ) : "N/A"}
          </span>
        </div>
        <div className="info-item">
          <span className="info-label">SSM Agent</span>
          <span className="info-value mono">{detail.agent_version || "N/A"}</span>
        </div>
      </div>
      <div className="patch-summary">
        <div className="patch-stat green">
          <span className="stat-value">{detail.installed_count}</span>
          <span className="stat-label">Installed</span>
        </div>
        <div className="patch-stat red">
          <span className="stat-value">{detail.missing_count}</span>
          <span className="stat-label">Missing</span>
        </div>
        <div className="patch-stat amber">
          <span className="stat-value">{detail.failed_count}</span>
          <span className="stat-label">Failed</span>
        </div>
      </div>

      {(loadingApps || applications.length > 0) && (
        appsCollapsed ? (
          <button className="section-expand-btn" onClick={() => { setAppsCollapsed(false); localStorage.setItem("patchops:apps-collapsed", ""); }}>
            Show Installed Applications ({applications.length})
          </button>
        ) : (
          <div className="section">
            <div className="section-header-row">
              <h3>Installed Applications ({applications.length})</h3>
              <button className="section-hide-btn" onClick={() => { setAppsCollapsed(true); localStorage.setItem("patchops:apps-collapsed", "1"); }}>
                Hide
              </button>
            </div>
            {loadingApps ? (
              <div className="placeholder"><div className="spinner" /><p>Loading applications...</p></div>
            ) : (
              <DataTable
                columns={[
                  { key: "name", label: "Name", sortable: true, filterable: true },
                  { key: "version", label: "Installed", sortable: true, width: "120px" },
                  { key: "target_version", label: "Target", sortable: true, width: "120px", render: (v: string) => v ? v : "—" },
                  { key: "upgrade_status", label: "Status", sortable: true, filterable: true, width: "140px", render: (v: string) => {
                    if (!v) return <span style={{ color: "var(--text-muted)" }}>—</span>;
                    const label = v === "up_to_date" ? "Up to Date" : v === "outdated" ? "Outdated" : v === "not_installed" ? "Not Installed" : "Managed";
                    return <StatusIndicator status={label} />;
                  }},
                  { key: "publisher", label: "Publisher", sortable: true, filterable: true, width: "200px" },
                  { key: "architecture", label: "Arch", sortable: true, filterable: true, width: "80px" },
                ]}
                rows={applications}
                columnToggle
                columnToggleKey="sd-applications"
                emptyMessage="No applications found"
              />
            )}
          </div>
        )
      )}

      {(loadingHistory || executionGroups.length > 0) && (
        historyCollapsed ? (
          <button
            className="section-expand-btn"
            onClick={() => {
              setHistoryCollapsed(false);
              localStorage.setItem("patchops:history-collapsed", "");
            }}
          >
            Show Execution History ({filteredGroups.length})
          </button>
        ) : (
          <div className="section">
            <div className="section-header-row">
              <h3>Execution History ({filteredGroups.length})</h3>
              <button
                className="section-hide-btn"
                onClick={() => {
                  setHistoryCollapsed(true);
                  localStorage.setItem("patchops:history-collapsed", "1");
                }}
              >Hide</button>
            </div>
            {executionGroups.length > 0 && (
              <div className="filter-bar" style={{ marginBottom: 8 }}>
                <button className={`filter-btn${operationFilter === "all" ? " active" : ""}`} onClick={() => setOperationFilter("all")}>
                  All ({executionGroups.length})
                </button>
                {installCount > 0 && (
                  <button className={`filter-btn${operationFilter === "Install" ? " active" : ""}`} onClick={() => setOperationFilter("Install")}>
                    Install ({installCount})
                  </button>
                )}
                {scanCount > 0 && (
                  <button className={`filter-btn${operationFilter === "Scan" ? " active" : ""}`} onClick={() => setOperationFilter("Scan")}>
                    Scan ({scanCount})
                  </button>
                )}
                {otherCount > 0 && (
                  <button className={`filter-btn${operationFilter === "" ? " active" : ""}`} onClick={() => setOperationFilter("")}>
                    Other ({otherCount})
                  </button>
                )}
              </div>
            )}
            {loadingHistory ? (
              <div className="placeholder"><div className="spinner" /><p>Loading history...</p></div>
            ) : filteredGroups.length === 0 ? (
              <div className="placeholder"><p>No matching history</p></div>
            ) : (
              <div className="task-accordion">
                {filteredGroups.map((group) => (
                  <ExecutionGroupSection
                    key={group.execution_id}
                    group={group}
                    onTaskClick={openRecord}
                  />
                ))}
              </div>
            )}
          </div>
        )
      )}

      <div className="section">
        <h3>Patches ({detail.patches.length})</h3>
        <DataTable columns={patchColumns} rows={detail.patches} emptyMessage="No patch data available" columnToggle columnToggleKey="patches" />
      </div>

      <DrawerPanel
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        title={drawerRec?.task_label || "Patch Run"}
        subtitle={drawerRec?.window_name || drawerRec?.window_id}
        statusBadge={drawerStatus}
      >
        <div className="drawer-meta-grid">
          <span className="drawer-meta-key">Document</span>
          <span className="drawer-meta-val">{drawerRec?.document_name || drawerRec?.output || "—"}</span>
          <span className="drawer-meta-key">Command ID</span>
          <span className="drawer-meta-val mono">{drawerRec?.command_id || "—"}</span>
          <span className="drawer-meta-key">Started</span>
          <span className="drawer-meta-val">{drawerRec?.start_time}</span>
          <span className="drawer-meta-key">Ended</span>
          <span className="drawer-meta-val">{drawerRec?.end_time ?? "—"}</span>
          {drawerRec?.status_detail && (
            <>
              <span className="drawer-meta-key">Detail</span>
              <span className="drawer-meta-val">{drawerRec.status_detail}</span>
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
                commandId={drawerRec?.command_id ?? ""}
                instanceId={instanceId}
              />
            ))}
          </div>
        )}
      </DrawerPanel>
    </div>
  );
}


function ExecutionGroupSection({ group, onTaskClick }: {
  group: ExecutionGroup;
  onTaskClick: (rec: PatchHistoryRecord) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const headerTime = group.start_time?.replace("T", " ").replace(/:\d{2}Z$/, "") || "Unknown";

  return (
    <div className="task-section">
      <button
        className={`task-section-header${expanded ? " expanded" : ""}`}
        onClick={() => setExpanded(!expanded)}
      >
        <span className="task-expand-icon">{expanded ? "▼" : "▶"}</span>
        <span className="task-label">{headerTime}</span>
        <span className="task-doc-name" style={{ flex: 1 }}>{group.window_name || group.window_id}</span>
        <StatusIndicator status={group.status} />
      </button>
      {expanded && (
        <div className="task-section-body">
          <DataTable
            columns={taskColumns}
            rows={group.records}
            emptyMessage="No task data"
            onRowClick={(row) => onTaskClick(row as PatchHistoryRecord)}
          />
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
