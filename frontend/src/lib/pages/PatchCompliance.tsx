import { useState, useEffect, useMemo } from "react";
import { invoke } from "../wails";
import type { PatchComplianceItem, ManagedInstance, TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import StatusIndicator from "../components/StatusIndicator";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  onNavigate: (tab: TabId, context?: any) => void;
  autoFilter?: string;
}

function ScanAge({ value }: { value: string | null }) {
  if (!value) return <span className="scan-age critical">No scan data</span>;
  const days = Math.floor((Date.now() - new Date(value).getTime()) / 86400000);
  const label = days === 0 ? "Today" : days === 1 ? "1 day ago" : `${days} days ago`;
  const cls = days > 30 ? "critical" : days > 20 ? "warning" : "ok";
  return <span className={`scan-age ${cls}`}>{label}</span>;
}

const columns = [
  { key: "display_name", label: "Instance", sortable: true, filterable: true },
  { key: "platform", label: "Platform", sortable: true, filterable: true, width: "90px" },
  { key: "operating_system", label: "Operating System", sortable: true, filterable: true, width: "180px" },
  { key: "instance_type", label: "Type", sortable: true, filterable: true, width: "110px" },
  { key: "state", label: "State", sortable: true, filterable: true, width: "90px", render: (v: string) => <StatusIndicator status={v} /> },
  { key: "ip_address", label: "IP Address", sortable: true, filterable: true, width: "120px" },
  { key: "display_baseline", label: "Baseline", sortable: true, filterable: true },
  { key: "compliance_status", label: "Compliance", sortable: true, filterable: true, width: "130px", render: (v: string) => <StatusIndicator status={v} /> },
  { key: "last_patch_status", label: "Last Patch", sortable: true, filterable: true, width: "120px", render: (v: string) => v ? <StatusIndicator status={v} /> : <span style={{ color: "var(--text-secondary)" }}>—</span> },
  { key: "last_patch_time", label: "Last Patch Date", sortable: true, filterable: true, width: "150px", render: (v: string | null) => {
    if (!v) return <span style={{ color: "var(--text-secondary)" }}>—</span>;
    const d = new Date(v);
    return <span title={d.toISOString()}>{d.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" })} {d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" })}</span>;
  }},
  { key: "last_scan_time", label: "Last Scan", sortable: true, filterable: true, width: "130px", render: (v: string | null) => <ScanAge value={v} /> },
  { key: "installed_count", label: "Installed", sortable: true, filterable: true, width: "85px" },
  { key: "missing_count", label: "Missing", sortable: true, filterable: true, width: "80px" },
  { key: "failed_count", label: "Failed", sortable: true, filterable: true, width: "70px" },
  { key: "agent_version", label: "SSM Agent", sortable: true, filterable: true, width: "120px" },
];

export default function PatchCompliance({ connected = false, onNavigate, autoFilter }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["compliance", "instances"]);
  const [items, setItems] = useState<PatchComplianceItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState<string>(autoFilter || "all");

  const filtered = useMemo(() => {
    if (filter === "all") return items;
    if (filter === "FAILED") return items.filter(i => i.failed_count > 0);
    if (filter === "OFFLINE") return items.filter(i => i.state === "stopped");
    return items.filter(i => i.compliance_status === filter);
  }, [items, filter]);
  const compliantCount = useMemo(() => items.filter(i => i.compliance_status === "COMPLIANT").length, [items]);
  const nonCompliantCount = useMemo(() => items.filter(i => i.compliance_status === "NON_COMPLIANT").length, [items]);
  const unmanagedCount = useMemo(() => items.filter(i => i.compliance_status === "Unmanaged").length, [items]);
  const failedCount = useMemo(() => items.filter(i => i.failed_count > 0).length, [items]);
  const offlineCount = useMemo(() => items.filter(i => i.state === "stopped").length, [items]);
  const displayRows = useMemo(() =>
    filtered.map(i => ({ ...i, display_name: i.instance_name || i.instance_id, display_baseline: i.baseline_name || i.baseline_id })),
    [filtered]
  );

  useEffect(() => {
    if (autoFilter) setFilter(autoFilter);
  }, [autoFilter]);

  useEffect(() => {
    if (connected) load();
  }, [connected, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      const [compliance, allInstances] = await Promise.all([
        invoke<PatchComplianceItem[]>("list_patch_compliance_cached"),
        invoke<ManagedInstance[]>("list_managed_instances"),
      ]);
      const managedIds = new Set(compliance.map(c => c.instance_id));
      const unmanaged: PatchComplianceItem[] = allInstances
        .filter(inst => !managedIds.has(inst.instance_id) && !inst.ping_status && !inst.agent_version)
        .map(inst => ({
          instance_id: inst.instance_id,
          instance_name: inst.name,
          platform: inst.platform,
          operating_system: inst.platform_name,
          instance_type: inst.instance_type,
          state: inst.state,
          ip_address: inst.ip_address,
          agent_version: "",
          baseline_id: "",
          baseline_name: "",
          compliance_status: "Unmanaged",
          severity_counts: { critical: 0, important: 0, high: 0, moderate: 0, medium: 0, low: 0, informational: 0, unspecified: 0 },
          installed_count: 0,
          missing_count: 0,
          failed_count: 0,
          last_scan_time: null,
          last_patch_status: "",
          last_patch_time: null,
        }));
      setItems([...compliance, ...unmanaged]);
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Patch Compliance</h2>
          <InfoSheet title="Patch Compliance">
            <h4>What is this page?</h4>
            <p>Shows the patch compliance status of every managed instance in your fleet. Each row represents one EC2 instance and its current patch state against its assigned baseline.</p>
            <h4>Key columns</h4>
            <ul>
              <li><strong>Compliance</strong> — Compliant (all patches installed) or Non-Compliant (missing or failed patches)</li>
              <li><strong>Platform / Operating System</strong> — Platform type (Windows/Linux) and full OS name from SSM</li>
              <li><strong>Last Scan</strong> — When AWS last evaluated this instance's patch state. Warning at 20+ days, critical at 30+ days.</li>
              <li><strong>Installed / Missing / Failed</strong> — Patch counts from the most recent scan</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Data comes from <code>DescribeInstancePatchStates</code> and <code>DescribeInstanceInformation</code> in AWS Systems Manager, combined with <code>DescribeInstances</code> from EC2.</p>
            <h4>Tips</h4>
            <ul>
              <li>Click any row to view full server detail including individual patches</li>
              <li>Use the filter pills to quickly isolate non-compliant instances</li>
              <li>Use the gear icon to show/hide columns — your selection is saved</li>
              <li>Click any column header filter icon to filter by specific values</li>
              <li>A stale "Last Scan" may indicate the instance is offline or the scan maintenance window is misconfigured</li>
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
      {loading && items.length === 0 ? (
        <div className="placeholder"><div className="spinner" /><p>Loading compliance data...</p></div>
      ) : (
        <DataTable
          columns={columns}
          rows={displayRows}
          emptyMessage="No compliance data"
          onRowClick={(row) => onNavigate("server-detail", { instanceId: row.instance_id, instanceName: row.display_name || row.instance_id })}
          columnToggle
          columnToggleKey="compliance"
          toolbarLeft={
            <div className="filter-bar">
              <button className={`filter-btn${filter === "all" ? " active" : ""}`} onClick={() => setFilter("all")}>
                All ({items.length})
              </button>
              <button className={`filter-btn${filter === "COMPLIANT" ? " active" : ""}`} onClick={() => setFilter("COMPLIANT")}>
                Compliant ({compliantCount})
              </button>
              <button className={`filter-btn${filter === "NON_COMPLIANT" ? " active" : ""}`} onClick={() => setFilter("NON_COMPLIANT")}>
                Non-Compliant ({nonCompliantCount})
              </button>
              {failedCount > 0 && (
                <button className={`filter-btn${filter === "FAILED" ? " active" : ""}`} onClick={() => setFilter("FAILED")}>
                  Failed Installs ({failedCount})
                </button>
              )}
              {offlineCount > 0 && (
                <button className={`filter-btn${filter === "OFFLINE" ? " active" : ""}`} onClick={() => setFilter("OFFLINE")}>
                  Offline ({offlineCount})
                </button>
              )}
              {unmanagedCount > 0 && (
                <button className={`filter-btn${filter === "Unmanaged" ? " active" : ""}`} onClick={() => setFilter("Unmanaged")}>
                  Unmanaged ({unmanagedCount})
                </button>
              )}
            </div>
          }
        />
      )}
    </div>
  );
}
