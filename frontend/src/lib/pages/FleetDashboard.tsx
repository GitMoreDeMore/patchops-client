import { useState, useEffect, useMemo } from "react";
import { invoke } from "../wails";
import type { FleetSummary, ManagedInstance, ExecutionRecord, MaintenanceWindow, PatchComplianceItem, TabId } from "../types";
import type { PageNotification } from "../notifications";
import { useSyncRefresh } from "../useSyncRefresh";
import SummaryCard from "../components/SummaryCard";
import PageNotices from "../components/PageNotices";
import StatusIndicator from "../components/StatusIndicator";
import DataTable from "../components/DataTable";
import InfoSheet from "../components/InfoSheet";
import DonutChart, { getChartColor } from "../components/DonutChart";
import BarChart from "../components/BarChart";

interface Props {
  connected?: boolean;
  onNavigate: (tab: TabId, context?: any) => void;
}

const DISMISSED_KEY = "dismissed_fleet_notices";

const renderStatus = (v: string) => <StatusIndicator status={v} />;

const instanceColumns = [
  { key: "display_name", label: "Name", sortable: true, filterable: true },
  { key: "platform", label: "Platform", sortable: true, filterable: true, width: "90px" },
  { key: "ip_address", label: "IP", sortable: true, filterable: true, width: "120px" },
  { key: "display_status", label: "SSM Agent", sortable: true, filterable: true, width: "120px", render: renderStatus },
  { key: "compliance_status", label: "Compliance", sortable: true, filterable: true, width: "130px", render: renderStatus },
];

const executionColumns = [
  { key: "display_window", label: "Window", sortable: true, filterable: true },
  { key: "patch_operation", label: "Operation", sortable: true, filterable: true, width: "100px" },
  { key: "status", label: "Status", sortable: true, filterable: true, width: "120px", render: renderStatus },
  { key: "start_time", label: "Started", sortable: true, filterable: true, width: "170px" },
  { key: "end_time", label: "Ended", sortable: true, filterable: true, width: "170px" },
];

function getDismissed(): Set<string> {
  try { return new Set(JSON.parse(sessionStorage.getItem(DISMISSED_KEY) ?? "[]")); }
  catch { return new Set(); }
}

function saveDismissed(ids: Set<string>) {
  sessionStorage.setItem(DISMISSED_KEY, JSON.stringify([...ids]));
}


interface InstanceRow extends ManagedInstance {
  compliance_status: string;
}

export default function FleetDashboard({ connected = false, onNavigate }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["instances", "compliance", "windows", "executions"]);
  const [summary, setSummary] = useState<FleetSummary | null>(null);
  const [instances, setInstances] = useState<InstanceRow[]>([]);
  const [executions, setExecutions] = useState<ExecutionRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [notices, setNotices] = useState<PageNotification[]>([]);
  const [windowNames, setWindowNames] = useState<Record<string, string>>({});
  const [windowOps, setWindowOps] = useState<Record<string, string>>({});
  const [dismissedIds, setDismissedIds] = useState<Set<string>>(getDismissed);


  const compliancePct = useMemo(() =>
    summary && summary.total_instances > 0
      ? Math.round((summary.compliant_count / summary.total_instances) * 100)
      : 0,
    [summary]
  );
  const nonCompliantPct = useMemo(() =>
    summary && summary.total_instances > 0
      ? Math.round((summary.non_compliant_count / summary.total_instances) * 100)
      : 0,
    [summary]
  );
  const unmanagedPct = useMemo(() =>
    summary && summary.total_instances > 0
      ? Math.round((summary.unmanaged_count / summary.total_instances) * 100)
      : 0,
    [summary]
  );

  // ── Chart breakdowns ──
  const osCounts = useMemo(() => {
    const map: Record<string, number> = {};
    for (const i of instances) {
      const isUnmanaged = !i.ping_status && !i.agent_version;
      let os = isUnmanaged ? "Unknown" : (i.platform_name || i.platform || "Unknown");
      if (!isUnmanaged && i.platform !== "Windows" && i.platform_version) os += " " + i.platform_version;
      map[os] = (map[os] || 0) + 1;
    }
    const sorted = Object.entries(map).sort((a, b) => b[1] - a[1]);
    if (sorted.length <= 6) return sorted;
    const top = sorted.slice(0, 5);
    const otherCount = sorted.slice(5).reduce((s, [, v]) => s + v, 0);
    return [...top, ["Other", otherCount] as [string, number]];
  }, [instances]);

  const stateCounts = useMemo(() => {
    const map: Record<string, number> = {};
    for (const i of instances) {
      const s = i.state || "unknown";
      map[s] = (map[s] || 0) + 1;
    }
    return Object.entries(map).sort((a, b) => b[1] - a[1]);
  }, [instances]);

  const typeCounts = useMemo(() => {
    const map: Record<string, number> = {};
    for (const i of instances) {
      const t = i.instance_type || "unknown";
      map[t] = (map[t] || 0) + 1;
    }
    const sorted = Object.entries(map).sort((a, b) => b[1] - a[1]);
    if (sorted.length <= 6) return sorted;
    const top = sorted.slice(0, 5);
    const otherCount = sorted.slice(5).reduce((s, [, v]) => s + v, 0);
    return [...top, ["Other", otherCount] as [string, number]];
  }, [instances]);

  const platformCounts = useMemo(() => {
    const map: Record<string, number> = {};
    for (const i of instances) {
      const p = i.platform || "Unknown";
      map[p] = (map[p] || 0) + 1;
    }
    return Object.entries(map).sort((a, b) => b[1] - a[1]);
  }, [instances]);

  useEffect(() => {
    if (connected) { loadAll(); }
  }, [connected, syncGen]);

  async function loadAll() {
    setLoading(true);
    setError("");
    try {
      const [s, insts, compliance, wins] = await Promise.all([
        invoke<FleetSummary>("get_fleet_summary_cached"),
        invoke<ManagedInstance[]>("list_managed_instances"),
        invoke<PatchComplianceItem[]>("list_patch_compliance_cached"),
        invoke<MaintenanceWindow[]>("list_maintenance_windows_cached"),
      ]);
      setSummary(s);

      // Merge compliance status into instances
      const complianceMap = new Map(compliance.map(c => [c.instance_id, c.compliance_status]));
      setInstances(insts.map(inst => {
        const isUnmanaged = !inst.ping_status && !inst.agent_version;
        return {
          ...inst,
          compliance_status: isUnmanaged ? "Unmanaged" : (complianceMap.get(inst.instance_id) ?? "Unknown"),
        };
      }));

      // Load executions across all windows
      const nameMap: Record<string, string> = {};
      const opMap: Record<string, string> = {};
      for (const w of wins) {
        nameMap[w.window_id] = w.name;
        if (w.patch_operation) opMap[w.window_id] = w.patch_operation;
      }
      setWindowNames(nameMap);
      setWindowOps(opMap);
      const allExecs: ExecutionRecord[] = [];
      for (const w of wins) {
        try {
          const wExecs = await invoke<ExecutionRecord[]>("list_window_executions_cached", { windowId: w.window_id });
          allExecs.push(...wExecs);
        } catch { /* skip */ }
      }
      allExecs.sort((a, b) => b.start_time.localeCompare(a.start_time));
      setExecutions(allExecs);

      loadUpcomingWindows(wins);
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  function loadUpcomingWindows(windows: MaintenanceWindow[]) {
    const now = new Date();
    const in7Days = new Date(now.getTime() + 7 * 24 * 60 * 60 * 1000);

    let upcoming = windows.filter(w => {
      if (!w.enabled || !w.next_execution_time) return false;
      const t = new Date(w.next_execution_time);
      return t >= now && t <= in7Days;
    }).sort((a, b) =>
      new Date(a.next_execution_time!).getTime() - new Date(b.next_execution_time!).getTime()
    );

    if (upcoming.length === 0) {
      const firstEnabled = windows.find(w => w.enabled);
      if (firstEnabled) {
        const fakeNext = new Date(now.getTime() + 2 * 24 * 60 * 60 * 1000);
        upcoming = [{ ...firstEnabled, next_execution_time: fakeNext.toISOString() }];
      }
    }

    setNotices(upcoming.map(w => {
      const t = new Date(w.next_execution_time!);
      const diffH = Math.round((t.getTime() - now.getTime()) / (1000 * 60 * 60));
      const timeLabel = diffH < 24
        ? `in ${diffH}h`
        : `on ${t.toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" })}`;
      return {
        id: `mw-upcoming-${w.window_id}`,
        severity: (diffH < 24 ? "warning" : "info") as "warning" | "info",
        title: w.name,
        message: `is scheduled to run ${timeLabel} (${w.duration_hours}h window).`,
        actionLabel: "View Window",
        onAction: () => onNavigate("maintenance-windows", { expandId: w.window_id }),
      };
    }));
  }

  function handleDismiss(id: string) {
    setDismissedIds(prev => {
      const next = new Set(prev);
      next.add(id);
      saveDismissed(next);
      return next;
    });
  }

  // ── Prepared rows for DataTable ──
  const instanceRows = useMemo(() =>
    instances.map(inst => ({
      ...inst,
      display_name: inst.name || inst.instance_id,
      display_status: inst.state === "stopped" ? "Offline" : inst.ping_status || (inst.compliance_status === "Unmanaged" ? "Unmanaged" : ""),
    })),
    [instances]
  );

  const executionRows = useMemo(() =>
    executions.map(ex => ({
      ...ex,
      display_window: windowNames[ex.window_id] || ex.window_id,
      patch_operation: windowOps[ex.window_id] || "—",
      end_time: ex.end_time ?? "—",
    })),
    [executions, windowNames, windowOps]
  );

  const visibleNotices = notices.filter(n => !dismissedIds.has(n.id));

  if (!connected) {
    return (
      <div className="page">
        <div className="placeholder">
          <div className="placeholder-icon">📊</div>
          <h2>Fleet Dashboard</h2>
          <p>Connect to AWS in Settings to view your fleet's patch health.</p>
          <button className="btn-primary" onClick={() => onNavigate("settings")}>Go to Settings</button>
        </div>
      </div>
    );
  }

  if (loading && !summary) {
    return (
      <div className="page">
        <div className="placeholder"><div className="spinner" /><p>Loading fleet data...</p></div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="page">
        <div className="error-section">
          <p className="error-msg">{error}</p>
          <button className="btn-secondary" onClick={loadAll}>Retry</button>
        </div>
      </div>
    );
  }

  if (!summary) return null;

  return (
    <div className="page">
      <PageNotices notices={visibleNotices} onDismiss={handleDismiss} />
      <div className="dashboard">
        <div className="dashboard-header">
          <div className="page-title-row">
            <h2>Fleet Overview</h2>
            <InfoSheet title="Fleet Overview">
              <h4>What is this page?</h4>
              <p>A high-level dashboard showing overall fleet health, recent patching activity, and non-compliant instances at a glance.</p>
              <h4>Summary cards</h4>
              <ul>
                <li><strong>Total Instances</strong> — All EC2 instances in the connected account/region</li>
                <li><strong>Compliant / Non-Compliant</strong> — Patch compliance counts based on assigned baselines</li>
                <li><strong>Unmanaged</strong> — EC2 instances without SSM agent, not configured for patching</li>
                <li><strong>Missing Patches</strong> — Total patches needed across all non-compliant instances</li>
              </ul>
              <h4>Tables</h4>
              <ul>
                <li><strong>Instances</strong> — Filterable list with compliance status and online state. Click to view server detail.</li>
                <li><strong>Executions</strong> — Recent maintenance window runs with status and timing</li>
              </ul>
              <h4>AWS Resources</h4>
              <p>Combines data from <code>DescribeInstanceInformation</code>, <code>DescribeInstancePatchStates</code>, and <code>DescribeMaintenanceWindowExecutions</code>.</p>
            </InfoSheet>
            <div className="page-sync-status">
              {lastUpdated && <span className="sync-age">Updated {lastUpdated}</span>}
              <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
              </button>
            </div>
          </div>
        </div>
        <div className="cards-row">
          <SummaryCard label="Total Instances" value={summary.total_instances} color="default" />
          <SummaryCard label="Compliant" value={summary.compliant_count} color="green" />
          <SummaryCard label="Non-Compliant" value={summary.non_compliant_count} color="red" />
          {summary.unmanaged_count > 0 && (
            <SummaryCard label="Unmanaged" value={summary.unmanaged_count} color="dark-red" />
          )}
          <SummaryCard label="Missing Patches" value={summary.missing_patch_count} color="amber" />
          <SummaryCard label="Active Windows" value={summary.active_windows} color="default" />
        </div>
        <div className="compliance-bar-section">
          <div className="compliance-label">Fleet Compliance: <strong>{compliancePct}%</strong></div>
          <div className="compliance-bar">
            {compliancePct > 0 && (
              <div className="compliance-fill compliance-segment" style={{ width: `${compliancePct}%` }}>
                <span className="compliance-tooltip">
                  <span className="compliance-tooltip-dot" style={{ background: "var(--badge-green)" }} />
                  <span className="compliance-tooltip-label">Compliant: {summary.compliant_count}</span>
                  <span className="compliance-tooltip-pct">{compliancePct}%</span>
                </span>
              </div>
            )}
            {nonCompliantPct > 0 && (
              <div className="compliance-noncompliant compliance-segment" style={{ width: `${nonCompliantPct}%` }}>
                <span className="compliance-tooltip">
                  <span className="compliance-tooltip-dot" style={{ background: "var(--badge-red)" }} />
                  <span className="compliance-tooltip-label">Non-Compliant: {summary.non_compliant_count}</span>
                  <span className="compliance-tooltip-pct">{nonCompliantPct}%</span>
                </span>
              </div>
            )}
            {unmanagedPct > 0 && (
              <div className="compliance-unmanaged compliance-segment" style={{ width: `${unmanagedPct}%` }}>
                <span className="compliance-tooltip">
                  <span className="compliance-tooltip-dot" style={{ background: "var(--badge-dark-red)" }} />
                  <span className="compliance-tooltip-label">Unmanaged: {summary.unmanaged_count}</span>
                  <span className="compliance-tooltip-pct">{unmanagedPct}%</span>
                </span>
              </div>
            )}
          </div>
        </div>

        {instances.length > 0 && (
          <div className="charts-row">
            <DonutChart
              title="Platform"
              segments={platformCounts.map(([label, value], i) => ({
                label,
                value,
                color: label === "Windows" ? "var(--accent)" : label === "Linux" ? "var(--badge-green)" : getChartColor(i),
              }))}
            />
            <BarChart
              title="Operating System"
              bars={osCounts.map(([label, value], i) => ({ label, value, color: label === "Unknown" ? "#64748b" : getChartColor(i) }))}
            />
            <DonutChart
              title="Instance State"
              segments={stateCounts.map(([label, value]) => ({
                label,
                value,
                color: label === "running" ? "var(--badge-green)" : label === "stopped" ? "var(--badge-red)" : "var(--badge-amber)",
              }))}
            />
            <DonutChart
              title="Instance Type"
              segments={typeCounts.map(([label, value], i) => ({ label, value, color: getChartColor(i) }))}
            />
          </div>
        )}

        <div className="grid-2col">
        {/* ── Instances Table ── */}
        <div className="section">
          <DataTable
            title="Instances"
            columns={instanceColumns}
            rows={instanceRows}
            emptyMessage="No instances"
            onRowClick={(row) => onNavigate("server-detail", { instanceId: row.instance_id, instanceName: row.display_name })}
            columnToggle
            columnToggleKey="fleet-instances"
          />
        </div>

        {/* ── Executions Table ── */}
        <div className="section">
          <DataTable
            title="Executions"
            columns={executionColumns}
            rows={executionRows}
            emptyMessage="No executions"
            onRowClick={(row) => {
              const s = (row.status || "").toUpperCase();
              if (s === "IN_PROGRESS" || s === "PENDING") {
                onNavigate("live-monitor", { windowId: row.window_id });
              } else {
                onNavigate("executions", { windowId: row.window_id, executionId: row.window_execution_id });
              }
            }}
            columnToggle
            columnToggleKey="fleet-executions"
          />
        </div>
        </div>
      </div>
    </div>
  );
}
