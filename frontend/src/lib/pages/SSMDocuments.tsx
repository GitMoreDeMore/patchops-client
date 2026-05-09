import { useState, useEffect, useMemo } from "react";
import { invoke } from "../wails";
import type { SSMDocument, TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  onNavigate?: (tab: TabId, context?: any) => void;
}

function sourceBadge(v: string) {
  if (v === "custom") return <span className="badge badge-green">Custom</span>;
  return <span className="badge badge-default">MW-Referenced</span>;
}

const columns = [
  { key: "document_name", label: "Name", sortable: true },
  { key: "source", label: "Source", sortable: true, filterable: true, width: "140px", render: (v: string) => sourceBadge(v) },
  { key: "document_type", label: "Type", sortable: true, width: "120px" },
  { key: "status", label: "Status", sortable: true, width: "100px" },
  { key: "platforms_display", label: "Platforms", sortable: true, width: "160px" },
  { key: "description", label: "Description", sortable: false },
];

export default function SSMDocuments({ connected = false, onNavigate }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["documents"]);
  const [documents, setDocuments] = useState<SSMDocument[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (connected) load();
  }, [connected, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setDocuments(await invoke<SSMDocument[]>("list_ssm_documents_cached"));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  const rows = useMemo(() =>
    documents.map(d => {
      let platforms = "";
      try { platforms = JSON.parse(d.platform_types).join(", "); } catch { platforms = d.platform_types; }
      return { ...d, platforms_display: platforms };
    }),
    [documents]
  );

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>SSM Documents</h2>
          <InfoSheet title="SSM Documents">
            <h4>What is this page?</h4>
            <p>Lists your custom SSM documents and documents referenced by maintenance window tasks.</p>
            <h4>Document types</h4>
            <ul>
              <li><strong>Command</strong> — Run scripts on instances (e.g., pre-patch health checks)</li>
              <li><strong>Automation</strong> — Multi-step workflows with approval gates and error handling</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Data from <code>ListDocuments</code>, <code>DescribeDocument</code>, and <code>GetDocument</code>. Click a row to view the full document content.</p>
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
      {loading && documents.length === 0 ? (
        <div className="placeholder"><div className="spinner" /><p>Loading documents...</p></div>
      ) : (
        <DataTable
          columns={columns}
          rows={rows}
          emptyMessage="No documents found"
          onRowClick={onNavigate ? (row) => onNavigate("document-detail", { documentName: row.document_name }) : undefined}
        />
      )}
    </div>
  );
}
