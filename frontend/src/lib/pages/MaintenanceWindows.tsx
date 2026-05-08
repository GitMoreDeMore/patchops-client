import { useState, useEffect, useMemo } from "react";
import { invoke } from "../wails";
import type { MaintenanceWindow, TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import StatusIndicator from "../components/StatusIndicator";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  onNavigate: (tab: TabId, context?: any) => void;
}

const windowColumns = [
  { key: "name", label: "Name", sortable: true, filterable: true },
  { key: "window_id", label: "Window ID", sortable: true, filterable: true, width: "200px" },
  { key: "patch_operation", label: "Operation", sortable: true, filterable: true, width: "100px" },
  { key: "schedule", label: "Schedule", sortable: true, filterable: true },
  { key: "duration_hours", label: "Duration (hrs)", sortable: true, filterable: true, width: "110px" },
  { key: "cutoff_hours", label: "Cutoff (hrs)", sortable: true, filterable: true, width: "100px" },
  { key: "enabled_display", label: "Status", sortable: true, filterable: true, width: "90px", render: (v: string) => <StatusIndicator status={v} /> },
  { key: "next_execution_time", label: "Next Execution", sortable: true, filterable: true },
];

export default function MaintenanceWindows({ connected = false, onNavigate }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["windows"]);
  const [windows, setWindows] = useState<MaintenanceWindow[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState<string>("all");

  useEffect(() => {
    if (connected) load();
  }, [connected, syncGen]);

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

  const filtered = useMemo(() => {
    if (filter === "all") return windows;
    return windows.filter(w => (w.patch_operation || "") === filter);
  }, [windows, filter]);

  const installCount = useMemo(() => windows.filter(w => w.patch_operation === "Install").length, [windows]);
  const scanCount = useMemo(() => windows.filter(w => w.patch_operation === "Scan").length, [windows]);
  const otherCount = useMemo(() => windows.filter(w => !w.patch_operation).length, [windows]);

  const windowRows = filtered.map(w => ({
    ...w,
    enabled_display: w.enabled ? "Enabled" : "Disabled",
    patch_operation: w.patch_operation || "—",
  }));

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Maintenance Windows</h2>
          <InfoSheet title="Maintenance Windows">
            <h4>What is this page?</h4>
            <p>Lists all SSM Maintenance Windows in your account. These are scheduled time slots during which automated patching and other tasks run against your instances.</p>
            <h4>Key columns</h4>
            <ul>
              <li><strong>Operation</strong> — Whether the window runs Install (applies patches) or Scan (checks compliance only)</li>
              <li><strong>Schedule</strong> — Cron expression defining when the window runs</li>
              <li><strong>Duration / Cutoff</strong> — How long the window runs, and when it stops accepting new tasks</li>
              <li><strong>Status</strong> — Whether the window is active. Disabled windows won't execute.</li>
            </ul>
            <h4>Window types</h4>
            <ul>
              <li><strong>Install windows</strong> — Run <code>AWS-RunPatchBaseline</code> with Operation=Install to apply patches</li>
              <li><strong>Scan-only windows</strong> — Run the same document with Operation=Scan to evaluate compliance without installing</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Data from <code>DescribeMaintenanceWindows</code>. Click any row to see tasks, targets, and execution history.</p>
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
      {loading && windows.length === 0 ? (
        <div className="placeholder"><div className="spinner" /><p>Loading...</p></div>
      ) : (
        <DataTable
          columns={windowColumns}
          rows={windowRows}
          emptyMessage="No maintenance windows found"
          onRowClick={(row: any) => onNavigate("window-detail", { windowId: row.window_id, windowName: row.name || row.window_id })}
          columnToggle
          columnToggleKey="maint-windows"
          toolbarLeft={
            <div className="filter-bar">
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
          }
        />
      )}
    </div>
  );
}
