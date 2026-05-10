import { useState, useEffect, useMemo } from "react";
import { invoke } from "../wails";
import type { PatchPreviewWindow, PatchPreviewInstance, TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import StatusIndicator from "../components/StatusIndicator";
import InfoSheet from "../components/InfoSheet";
import DataTable from "../components/DataTable";

interface Props {
  connected?: boolean;
  onNavigate: (tab: TabId, context?: any) => void;
}

function severityOrder(s: string): number {
  switch (s) {
    case "Critical": return 0;
    case "Important": return 1;
    case "High": return 1;
    case "Moderate": return 2;
    case "Medium": return 2;
    case "Low": return 3;
    case "Informational": return 4;
    default: return 5;
  }
}

function sevClass(s: string): string {
  switch (s) {
    case "Critical": return "sev-critical";
    case "Important": return "sev-important";
    case "High": return "sev-high";
    case "Moderate":
    case "Medium": return "sev-medium";
    case "Low": return "sev-low";
    case "Informational": return "sev-info";
    default: return "sev-unspecified";
  }
}

function SeverityPill({ severity }: { severity: string }) {
  return <span className={`sev-pill ${sevClass(severity)}`}>{severity}</span>;
}

interface UniquePatch {
  title: string;
  kb_id: string;
  classification: string;
  severity: string;
  status: string;
  cve_ids: string;
  category: string;
  instances: string[];
}

function deduplicateWindow(pw: PatchPreviewWindow): UniquePatch[] {
  const map = new Map<string, UniquePatch>();
  for (const inst of pw.instances) {
    for (const p of (inst.patches || [])) {
      const key = p.kb_id || p.title;
      if (map.has(key)) {
        map.get(key)!.instances.push(inst.instance_name);
      } else {
        map.set(key, { title: p.title, kb_id: p.kb_id, classification: p.classification, severity: p.severity, status: p.status, cve_ids: p.cve_ids, category: "OS Patch", instances: [inst.instance_name] });
      }
    }
    // Merge package updates as rows
    for (const pkg of (inst.package_updates || [])) {
      const key = `pkg:${pkg.package_name}`;
      if (map.has(key)) {
        map.get(key)!.instances.push(inst.instance_name);
      } else {
        map.set(key, {
          title: pkg.package_name,
          kb_id: "",
          classification: pkg.action,
          severity: "",
          status: formatUpgradeStatus(pkg),
          cve_ids: "",
          category: "Package",
          instances: [inst.instance_name],
        });
      }
    }
  }
  // Sort: OS patches by severity first, then packages at the end
  return [...map.values()].sort((a, b) => {
    if (a.category !== b.category) return a.category === "OS Patch" ? -1 : 1;
    return severityOrder(a.severity) - severityOrder(b.severity);
  });
}

function formatUpgradeStatus(pkg: { upgrade_status: string; installed_version: string; target_version: string }): string {
  switch (pkg.upgrade_status) {
    case "not_installed": return "Not Installed";
    case "outdated": return `${pkg.installed_version} → ${pkg.target_version}`;
    case "up_to_date": return "Up to Date";
    default: return "Managed";
  }
}

function CategoryPill({ category }: { category: string }) {
  if (category === "Package") return <span className="badge badge-green">Package</span>;
  return <span className="badge badge-default">OS Patch</span>;
}

const instancePatchColumns = [
  { key: "category", label: "Category", sortable: true, filterable: true, width: "110px", render: (v: string) => <CategoryPill category={v} /> },
  { key: "title", label: "Patch", sortable: true, filterable: true },
  { key: "kb_id", label: "KB / Package", sortable: true, filterable: true, width: "120px" },
  { key: "classification", label: "Classification", sortable: true, filterable: true, width: "140px" },
  { key: "severity", label: "Severity", sortable: true, filterable: true, width: "100px", render: (v: string) => v ? <SeverityPill severity={v} /> : <span className="text-secondary">—</span> },
  { key: "status", label: "Status", sortable: true, filterable: true, width: "90px", render: (v: string) => <StatusIndicator status={v} /> },
  { key: "cve_ids", label: "CVEs", sortable: true, filterable: true, width: "140px" },
];

const windowPatchColumns = [
  { key: "window_name", label: "Maintenance Window", sortable: true, filterable: true, width: "160px", defaultHidden: true },
  { key: "category", label: "Category", sortable: true, filterable: true, width: "110px", render: (v: string) => <CategoryPill category={v} /> },
  { key: "title", label: "Patch", sortable: true, filterable: true },
  { key: "kb_id", label: "KB / Package", sortable: true, filterable: true, width: "120px" },
  { key: "classification", label: "Classification", sortable: true, filterable: true, width: "140px" },
  { key: "severity", label: "Severity", sortable: true, filterable: true, width: "100px", render: (v: string) => v ? <SeverityPill severity={v} /> : <span className="text-secondary">—</span> },
  { key: "status", label: "Status", sortable: true, filterable: true, width: "90px", render: (v: string) => <StatusIndicator status={v} /> },
  { key: "cve_ids", label: "CVEs", sortable: true, filterable: true, width: "140px" },
  { key: "instance_count", label: "Instances", sortable: true, width: "100px",
    render: (_: number, row: Record<string, any>) => (
      <span className="pp-inst-affected" title={row.instances_list}>{row.instance_count} server{row.instance_count !== 1 ? "s" : ""}</span>
    ),
    exportValue: (_: any, row: Record<string, any>) => row.instances_list,
  },
];

function WindowPatchTable({ pw }: { pw: PatchPreviewWindow }) {
  const rows = useMemo(() =>
    deduplicateWindow(pw).map(p => ({
      window_name: pw.window_name,
      category: p.category,
      title: p.title,
      kb_id: p.kb_id,
      classification: p.classification,
      severity: p.severity,
      status: p.status,
      cve_ids: p.cve_ids,
      instance_count: p.instances.length,
      instances_list: p.instances.join(", "),
    })),
  [pw]);
  if (rows.length === 0) return null;
  return (
    <div className="pp-patch-list">
      <DataTable
        columns={windowPatchColumns}
        rows={rows}
        columnToggle
        columnToggleKey={`pp-${pw.window_name.replace(/\s+/g, "-")}`}
        emptyMessage="No pending patches"
      />
    </div>
  );
}

function InstanceSection({ inst, onNavigate }: { inst: PatchPreviewInstance; onNavigate: Props["onNavigate"] }) {
  const [expanded, setExpanded] = useState(false);
  const rows = useMemo(() => {
    const patchRows = [...(inst.patches || [])]
      .sort((a, b) => severityOrder(a.severity) - severityOrder(b.severity))
      .map(p => ({ category: "OS Patch", title: p.title, kb_id: p.kb_id, classification: p.classification, severity: p.severity, status: p.status, cve_ids: p.cve_ids }));
    const pkgRows = (inst.package_updates || []).map(pkg => ({
      category: "Package",
      title: pkg.package_name,
      kb_id: "",
      classification: pkg.action,
      severity: "",
      status: formatUpgradeStatus(pkg),
      cve_ids: "",
    }));
    return [...patchRows, ...pkgRows];
  }, [inst]);

  const pkgCount = (inst.package_updates || []).length;
  const summary = [
    inst.missing_count > 0 ? `${inst.missing_count} missing` : "",
    inst.failed_count > 0 ? `${inst.failed_count} failed` : "",
    pkgCount > 0 ? `${pkgCount} pkg${pkgCount !== 1 ? "s" : ""}` : "",
  ].filter(Boolean).join(", ");

  return (
    <div className="pp-instance">
      <button className="pp-instance-header" onClick={() => setExpanded(e => !e)}>
        <div className="pp-inst-left">
          <span className="pp-inst-name">{inst.instance_name}</span>
          <span className="pp-inst-id mono">{inst.instance_id}</span>
        </div>
        <div className="pp-inst-right">
          <span className="pp-inst-count">{summary}</span>
          <svg className={`target-chevron${expanded ? " open" : ""}`} width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="6 9 12 15 18 9"/>
          </svg>
        </div>
      </button>
      {expanded && (
        <div className="pp-patch-list">
          <DataTable
            columns={instancePatchColumns}
            rows={rows}
            columnToggle
            columnToggleKey="pp-instance-patches"
            emptyMessage="No pending patches or packages"
          />
          <button className="pp-view-server" onClick={() => onNavigate("server-detail", { instanceId: inst.instance_id, instanceName: inst.instance_name })}>
            View Server Detail
          </button>
        </div>
      )}
    </div>
  );
}

function scanAgeDays(scanTime: string | null): number | null {
  if (!scanTime) return null;
  return Math.floor((Date.now() - new Date(scanTime).getTime()) / 86400000);
}

function StaleScanWarning({ instances }: { instances: PatchPreviewInstance[] }) {
  const critical: string[] = [];
  const warning: string[] = [];
  const noScan: string[] = [];
  for (const inst of instances) {
    const days = scanAgeDays(inst.last_scan_time);
    if (days === null) noScan.push(inst.instance_name);
    else if (days > 30) critical.push(inst.instance_name);
    else if (days > 20) warning.push(inst.instance_name);
  }
  if (critical.length === 0 && warning.length === 0 && noScan.length === 0) return null;
  return (
    <div className="pp-scan-warnings">
      {critical.length > 0 && (
        <div className="pp-scan-warn critical">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>
          </svg>
          <span>{critical.join(", ")} — last scan over 30 days ago</span>
        </div>
      )}
      {noScan.length > 0 && (
        <div className="pp-scan-warn critical">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>
          </svg>
          <span>{noScan.join(", ")} — no scan data available</span>
        </div>
      )}
      {warning.length > 0 && (
        <div className="pp-scan-warn warning">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>
          </svg>
          <span>{warning.join(", ")} — last scan over 20 days ago</span>
        </div>
      )}
    </div>
  );
}

function WindowSection({ pw, onNavigate }: { pw: PatchPreviewWindow; onNavigate: Props["onNavigate"] }) {
  const [view, setView] = useState<"patches" | "instances">("patches");
  const [expanded, setExpanded] = useState(true);
  const uniqueCount = useMemo(() => deduplicateWindow(pw).length, [pw]);

  return (
    <div className="pp-window">
      <StaleScanWarning instances={pw.instances} />
      <div className="pp-window-header" onClick={() => setExpanded(e => !e)} style={{ cursor: "pointer" }}>
        <div className="pp-window-left">
          <h3 className="pp-window-name"
            onClick={(e) => { e.stopPropagation(); onNavigate("maintenance-windows", { windowId: pw.window_id, windowName: pw.window_name }); }}>
            {pw.window_name}
          </h3>
          <span className="pp-window-schedule mono">{pw.schedule}</span>
          {pw.next_execution_time && (
            <span className="pp-window-next">Next: {new Date(pw.next_execution_time).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" })}</span>
          )}
        </div>
        <div className="pp-window-right">
          {pw.total_missing + pw.total_failed > 0 ? (
            <span className="pp-window-badge pending">{uniqueCount} patch{uniqueCount !== 1 ? "es" : ""} across {pw.instances.length} instance{pw.instances.length !== 1 ? "s" : ""}</span>
          ) : (
            <span className="pp-window-badge clean">All instances compliant</span>
          )}
          <svg className={`target-chevron${expanded ? " open" : ""}`} width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" style={{ marginLeft: 12 }}>
            <polyline points="6 9 12 15 18 9"/>
          </svg>
        </div>
      </div>
      {expanded && (<>
        {pw.instances.length > 0 && (
          <div className="pp-view-toggle">
            <div className="filter-bar">
              <button className={`filter-btn${view === "patches" ? " active" : ""}`} onClick={() => setView("patches")}>
                Patches ({uniqueCount})
              </button>
              <button className={`filter-btn${view === "instances" ? " active" : ""}`} onClick={() => setView("instances")}>
                By Instance ({pw.instances.length})
              </button>
            </div>
          </div>
        )}
        {pw.instances.length > 0 ? (
          view === "patches" ? (
            <WindowPatchTable pw={pw} />
          ) : (
            <div className="pp-instance-list">
              {pw.instances.map(inst => (
                <InstanceSection key={inst.instance_id} inst={inst} onNavigate={onNavigate} />
              ))}
            </div>
          )
        ) : (
          <div className="pp-empty">No pending patches or package updates for this window's targets.</div>
        )}
      </>)}
    </div>
  );
}

export default function PatchPreview({ connected = false, onNavigate }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["windows", "compliance", "patches", "inventory"]);
  const [previews, setPreviews] = useState<PatchPreviewWindow[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (connected) load();
  }, [connected, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setPreviews(await invoke<PatchPreviewWindow[]>("get_patch_preview"));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  // Deduplicate patches across all instances/windows by title
  const uniquePatches = useMemo(() => {
    const seen = new Map<string, { severity: string; status: string; instanceCount: number }>();
    for (const pw of previews) {
      for (const inst of pw.instances) {
        for (const p of (inst.patches || [])) {
          const key = p.kb_id ? p.kb_id : p.title;
          if (seen.has(key)) {
            seen.get(key)!.instanceCount++;
          } else {
            seen.set(key, { severity: p.severity, status: p.status, instanceCount: 1 });
          }
        }
      }
    }
    return seen;
  }, [previews]);

  const totalPackages = useMemo(() => {
    const seen = new Set<string>();
    for (const pw of previews) {
      for (const inst of pw.instances) {
        for (const pkg of (inst.package_updates || [])) {
          seen.add(pkg.package_name);
        }
      }
    }
    return seen.size;
  }, [previews]);

  const totalUnique = uniquePatches.size;
  const ALL_SEVERITIES = ["Critical", "Important", "Medium", "Low"];
  const sevBuckets = useMemo(() => {
    const counts: Record<string, number> = {};
    for (const sev of ALL_SEVERITIES) counts[sev] = 0;
    for (const [, p] of uniquePatches) {
      counts[p.severity] = (counts[p.severity] || 0) + 1;
    }
    // Return sorted by severity order
    return Object.entries(counts)
      .sort(([a], [b]) => severityOrder(a) - severityOrder(b));
  }, [uniquePatches]);

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Patch Preview</h2>
          <InfoSheet title="Patch Preview">
            <h4>What is this page?</h4>
            <p>Shows all patches and 3rd-party package updates expected during upcoming maintenance windows. This gives you a pre-execution view of what will change across your fleet.</p>
            <h4>How it works</h4>
            <ul>
              <li>Each enabled maintenance window is shown with its target instances</li>
              <li>Patches are aggregated from each instance's current missing/failed patch list</li>
              <li>The "Patches" view deduplicates across servers — the same KB applied to 5 servers counts as 1 patch</li>
              <li>The "By Instance" view shows per-server detail with expand/collapse</li>
            </ul>
            <h4>Scan warnings</h4>
            <p>If an instance hasn't been scanned recently, a warning banner appears. Stale scan data means the patch list may be incomplete or inaccurate.</p>
            <ul>
              <li><strong>Warning (amber)</strong> — Last scan was 20-30 days ago</li>
              <li><strong>Critical (red)</strong> — Last scan was 30+ days ago or no scan data exists</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Combines data from <code>DescribeInstancePatchStates</code>, maintenance window targets, and resource group membership to build the preview.</p>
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
      {loading && previews.length === 0 ? (
        <div className="placeholder"><div className="spinner" /><p>Building patch preview...</p></div>
      ) : previews.length === 0 ? (
        <div className="placeholder"><p>No enabled maintenance windows with pending patches.</p></div>
      ) : (
        <>
          <div className="pp-summary">
            <div className="pp-summary-item">
              <span className="pp-summary-value">{totalUnique}</span>
              <span className="pp-summary-label">Pending Patches</span>
            </div>
            {sevBuckets.map(([sev, count]) => (
              <div key={sev} className={`pp-summary-item ${sevClass(sev)}`}>
                <span className="pp-summary-value">{count}</span>
                <span className="pp-summary-label">{sev}</span>
              </div>
            ))}
            {totalPackages > 0 && (
              <div className="pp-summary-item">
                <span className="pp-summary-value" style={{ color: "var(--badge-green)" }}>{totalPackages}</span>
                <span className="pp-summary-label">Packages</span>
              </div>
            )}
          </div>

          {previews.map(pw => (
            <WindowSection key={pw.window_id} pw={pw} onNavigate={onNavigate} />
          ))}
        </>
      )}
    </div>
  );
}
