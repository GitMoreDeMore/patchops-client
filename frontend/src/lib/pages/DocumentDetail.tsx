import { useState, useEffect } from "react";
import { invoke } from "../wails";
import type { SSMDocumentDetail } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";

interface Props {
  documentName: string;
}

export default function DocumentDetail({ documentName }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["documents"]);
  const [detail, setDetail] = useState<SSMDocumentDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (documentName) load();
  }, [documentName, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setDetail(await invoke<SSMDocumentDetail>("get_ssm_document_cached", { documentName }));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  if (loading && !detail) return (
    <div className="page"><div className="placeholder"><div className="spinner" /><p>Loading document...</p></div></div>
  );
  if (error) return (
    <div className="page"><div className="error-msg">{error}</div></div>
  );
  if (!detail) return null;

  let platforms: string[] = [];
  try { platforms = JSON.parse(detail.platform_types); } catch { /* ignore */ }

  return (
    <div className="page">
      <div className="doc-header">
        <div className="bl-header-meta">
          <span className="doc-type-badge">{detail.document_type}</span>
          <span className="doc-format-badge">{detail.document_format}</span>
          <span className="doc-status-badge" data-status={detail.status}>{detail.status}</span>
          <span className={`badge ${detail.source === "custom" ? "badge-green" : "badge-default"}`}>
            {detail.source === "custom" ? "Custom" : "MW-Referenced"}
          </span>
          <div className="page-sync-status">
            {lastUpdated && <span className="sync-age">Updated {lastUpdated}</span>}
            <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
            </button>
          </div>
        </div>
        <h2 className="bl-title">{detail.document_name}</h2>
        {detail.description && <p className="bl-description">{detail.description}</p>}
      </div>

      <div className="doc-meta-grid">
        <span className="drawer-meta-key">Owner</span>
        <span className="drawer-meta-val mono">{detail.owner}</span>
        <span className="drawer-meta-key">Version</span>
        <span className="drawer-meta-val">{detail.document_version}</span>
        <span className="drawer-meta-key">Schema</span>
        <span className="drawer-meta-val">{detail.schema_version}</span>
        {detail.target_type && (
          <>
            <span className="drawer-meta-key">Target Type</span>
            <span className="drawer-meta-val mono">{detail.target_type}</span>
          </>
        )}
        <span className="drawer-meta-key">Created</span>
        <span className="drawer-meta-val">{detail.created_date ? new Date(detail.created_date).toLocaleDateString() : "—"}</span>
        {platforms.length > 0 && (
          <>
            <span className="drawer-meta-key">Platforms</span>
            <span className="drawer-meta-val">
              <span className="bl-chip-list">
                {platforms.map(p => <span key={p} className="bl-chip">{p}</span>)}
              </span>
            </span>
          </>
        )}
      </div>

      {detail.content && (
        <div className="doc-content-section">
          <h3 className="bl-section-title">Document Content</h3>
          <pre className="doc-content">{detail.content}</pre>
        </div>
      )}
    </div>
  );
}
