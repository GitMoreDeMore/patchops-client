import { useState, useEffect, useMemo } from "react";
import { invoke } from "../wails";
import type { PatchBaseline, TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  onNavigate?: (tab: TabId, context?: any) => void;
}

const columns = [
  { key: "name", label: "Name", sortable: true },
  { key: "baseline_id", label: "Baseline ID", sortable: true },
  { key: "operating_system", label: "OS", sortable: true, width: "120px" },
  { key: "is_default_display", label: "Default", sortable: true, width: "80px" },
  { key: "description", label: "Description", sortable: false },
];

export default function PatchBaselines({ connected = false, onNavigate }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["baselines"]);
  const [baselines, setBaselines] = useState<PatchBaseline[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (connected) load();
  }, [connected, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setBaselines(await invoke<PatchBaseline[]>("list_patch_baselines_cached"));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  const rows = useMemo(() =>
    baselines.map(b => ({ ...b, is_default_display: b.is_default ? "Yes" : "" })),
    [baselines]
  );

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Patch Baselines</h2>
          <InfoSheet title="Patch Baselines">
            <h4>What is this page?</h4>
            <p>Lists all Patch Baselines in your account. A baseline defines which patches are approved, rejected, and required for a given OS — it's the rulebook for compliance.</p>
            <h4>How baselines work</h4>
            <ul>
              <li><strong>Approval rules</strong> — Auto-approve patches by severity, classification, or age</li>
              <li><strong>Patch groups</strong> — Tag-based mapping of instances to baselines via the <code>PatchGroup</code> tag</li>
              <li><strong>Default baseline</strong> — Used for instances not assigned to a specific patch group</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Data from <code>DescribePatchBaselines</code> and <code>GetPatchBaseline</code>. Click a row to see the full baseline detail including approval rules and patch groups.</p>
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
      {loading && baselines.length === 0 ? (
        <div className="placeholder"><div className="spinner" /><p>Loading baselines...</p></div>
      ) : (
        <DataTable
          columns={columns}
          rows={rows}
          emptyMessage="No baselines found"
          onRowClick={onNavigate ? (row) => onNavigate("baseline-detail", { baselineId: row.baseline_id, baselineName: row.name || row.baseline_id }) : undefined}
        />
      )}
    </div>
  );
}
