import { useState, useEffect } from "react";
import { invoke } from "../wails";
import type { TabId } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DataTable from "../components/DataTable";
import InfoSheet from "../components/InfoSheet";

interface ResourceGroupDetail {
  name: string;
  description: string;
  query: string;
  instance_count: number;
  instances: { instance_id: string; name: string; platform: string; ip_address: string }[];
}

interface Props {
  connected?: boolean;
  onNavigate: (tab: TabId, context?: any) => void;
  expandId?: string;
}

const instanceColumns = [
  { key: "display_name", label: "Instance", sortable: true },
  { key: "platform", label: "Platform", sortable: true, width: "100px" },
  { key: "ip_address", label: "IP Address", sortable: true, width: "140px" },
];

function parseQuery(query: string): string {
  try {
    const parsed = JSON.parse(query);
    if (parsed.TagFilters) {
      return parsed.TagFilters
        .map((f: any) => `${f.Key} = ${f.Values?.join(", ")}`)
        .join(" | ");
    }
  } catch (_) {}
  return query || "No query";
}

export default function ResourceGroups({ connected = false, onNavigate, expandId }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["resource_groups"]);
  const [groups, setGroups] = useState<ResourceGroupDetail[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set());

  useEffect(() => {
    if (connected) load();
  }, [connected, syncGen]);

  useEffect(() => {
    if (expandId) {
      setExpandedGroups(prev => new Set([...prev, expandId]));
    }
  }, [expandId]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setGroups(await invoke<ResourceGroupDetail[]>("list_resource_groups_cached"));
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
          <h2>Resource Groups</h2>
          <InfoSheet title="Resource Groups">
            <h4>What is this page?</h4>
            <p>Shows AWS Resource Groups used as maintenance window targets. Resource groups define which instances are included in patching operations.</p>
            <h4>How resource groups work</h4>
            <ul>
              <li><strong>Tag-based queries</strong> — Groups are defined by tag filters (e.g., Environment=Production, PatchGroup=WinProd)</li>
              <li><strong>Dynamic membership</strong> — Instances matching the tag query are automatically included</li>
              <li><strong>Maintenance window targets</strong> — Windows reference resource groups to determine which instances to patch</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Data from <code>ListGroups</code> and <code>ListGroupResources</code> in AWS Resource Groups.</p>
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
      {loading && groups.length === 0 ? (
        <div className="placeholder"><div className="spinner" /><p>Loading resource groups...</p></div>
      ) : groups.length === 0 ? (
        <div className="placeholder"><p>No resource groups found</p></div>
      ) : (
        <div className="groups-list">
          {groups.map(group => (
            <div key={group.name} className="group-card">
              <button
                className="group-header"
                onClick={() => setExpandedGroups(prev => {
                  const next = new Set(prev);
                  next.has(group.name) ? next.delete(group.name) : next.add(group.name);
                  return next;
                })}
              >
                <div className="group-info">
                  <span className="group-name">{group.name}</span>
                  <span className="group-meta">{group.instance_count} instances</span>
                </div>
                <div className="group-tags">
                  <span className="tag-query">{parseQuery(group.query)}</span>
                </div>
                <span className="expand-icon">{expandedGroups.has(group.name) ? "▼" : "▶"}</span>
              </button>
              {expandedGroups.has(group.name) && (
                <div className="group-body">
                  {group.description && <p className="group-desc">{group.description}</p>}
                  <DataTable
                    columns={instanceColumns}
                    rows={group.instances.map(i => ({ ...i, display_name: i.name || i.instance_id }))}
                    emptyMessage="No instances in this group"
                    onRowClick={(row) => onNavigate("server-detail", { instanceId: row.instance_id, instanceName: row.display_name || row.instance_id })}
                  />
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
