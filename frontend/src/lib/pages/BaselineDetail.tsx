import { useState, useEffect } from "react";
import { invoke } from "../wails";
import type { PatchBaselineDetail, ApprovalRule } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import ComplianceBadge from "../components/ComplianceBadge";

interface Props {
  baselineId: string;
}

function osLabel(os: string) {
  const map: Record<string, string> = {
    WINDOWS: "Windows",
    AMAZON_LINUX: "Amazon Linux",
    AMAZON_LINUX_2: "Amazon Linux 2",
    AMAZON_LINUX_2023: "Amazon Linux 2023",
    UBUNTU: "Ubuntu",
    CENTOS: "CentOS",
    REDHAT_ENTERPRISE_LINUX: "RHEL",
    SUSE: "SUSE",
    DEBIAN: "Debian",
    ORACLE_LINUX: "Oracle Linux",
    MACOS: "macOS",
  };
  return map[os] || os;
}

function complianceBadgeStyle(level: string) {
  switch (level) {
    case "CRITICAL": return { background: "color-mix(in srgb,var(--badge-red) 12%,var(--surface))", color: "var(--badge-red)", border: "1px solid color-mix(in srgb,var(--badge-red) 30%,transparent)" };
    case "HIGH":     return { background: "color-mix(in srgb,var(--badge-red) 8%,var(--surface))", color: "var(--badge-red)", border: "1px solid color-mix(in srgb,var(--badge-red) 20%,transparent)" };
    case "MEDIUM":   return { background: "color-mix(in srgb,var(--badge-amber) 12%,var(--surface))", color: "var(--badge-amber)", border: "1px solid color-mix(in srgb,var(--badge-amber) 30%,transparent)" };
    case "LOW":      return { background: "color-mix(in srgb,var(--badge-green) 10%,var(--surface))", color: "var(--badge-green)", border: "1px solid color-mix(in srgb,var(--badge-green) 25%,transparent)" };
    default:         return { background: "var(--hover)", color: "var(--text-secondary)", border: "1px solid var(--border)" };
  }
}

function RuleCard({ rule, index }: { rule: ApprovalRule; index: number }) {
  const badge = complianceBadgeStyle(rule.compliance_level);
  return (
    <div className="bl-rule-card">
      <div className="bl-rule-header">
        <span className="bl-rule-num">Rule {index + 1}</span>
        <span className="bl-badge" style={badge}>{rule.compliance_level}</span>
        {rule.approve_after_days != null && (
          <span className="bl-approve-days">Auto-approve after <strong>{rule.approve_after_days}d</strong></span>
        )}
        {rule.approve_until_date && (
          <span className="bl-approve-days">Approve until <strong>{rule.approve_until_date}</strong></span>
        )}
        {rule.enable_non_security && <span className="bl-tag">Includes non-security</span>}
      </div>
      <div className="bl-filters">
        {rule.filters.map((f, i) => (
          <div key={i} className="bl-filter-row">
            <span className="bl-filter-key">{f.key}</span>
            <div className="bl-filter-values">
              {f.values.map(v => <span key={v} className="bl-chip">{v}</span>)}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

function Section({ title, children, empty }: { title: string; children?: React.ReactNode; empty?: string }) {
  return (
    <div className="bl-section">
      <h3 className="bl-section-title">{title}</h3>
      {children || <p className="bl-empty">{empty}</p>}
    </div>
  );
}

export default function BaselineDetail({ baselineId }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["baselines"]);
  const [detail, setDetail] = useState<PatchBaselineDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (baselineId) load();
  }, [baselineId, syncGen]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      setDetail(await invoke<PatchBaselineDetail>("get_baseline_detail", { baselineId }));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  if (loading && !detail) return (
    <div className="page"><div className="placeholder"><div className="spinner" /><p>Loading baseline...</p></div></div>
  );
  if (error) return (
    <div className="page"><div className="error-msg">{error}</div></div>
  );
  if (!detail) return null;

  const badgeStyle = complianceBadgeStyle(detail.approved_patches_compliance_level);

  return (
    <div className="page">
      {/* Header */}
      <div className="bl-header">
        <div className="bl-header-meta">
          <div className="bl-os-pill">{osLabel(detail.operating_system)}</div>
          {detail.is_default && <span className="bl-default-badge">AWS Default</span>}
          <div className="page-sync-status">
            {lastUpdated && <span className="sync-age">Updated {lastUpdated}</span>}
            <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
            </button>
          </div>
        </div>
        <h2 className="bl-title">{detail.name}</h2>
        <div className="bl-id">{detail.baseline_id}</div>
        {detail.description && <p className="bl-description">{detail.description}</p>}
        <div className="bl-dates">
          {detail.created_date && <span>Created: {new Date(detail.created_date).toLocaleDateString()}</span>}
          {detail.modified_date && detail.modified_date !== detail.created_date && (
            <span>Modified: {new Date(detail.modified_date).toLocaleDateString()}</span>
          )}
        </div>
      </div>

      <div className="bl-body">
        {/* Left column */}
        <div className="bl-col">
          {/* Patch Groups */}
          <Section title="Patch Groups">
            {detail.patch_groups.length > 0 ? (
              <div className="bl-chip-list">
                {detail.patch_groups.map(g => (
                  <span key={g} className="bl-chip bl-chip-group">{g}</span>
                ))}
              </div>
            ) : (
              <p className="bl-empty">No patch groups assigned</p>
            )}
          </Section>

          {/* Global Filters */}
          {detail.global_filters.length > 0 && (
            <Section title="Global Filters">
              <div className="bl-filters">
                {detail.global_filters.map((f, i) => (
                  <div key={i} className="bl-filter-row">
                    <span className="bl-filter-key">{f.key}</span>
                    <div className="bl-filter-values">
                      {f.values.map(v => <span key={v} className="bl-chip">{v}</span>)}
                    </div>
                  </div>
                ))}
              </div>
            </Section>
          )}

          {/* Approved Patches */}
          <Section title="Explicitly Approved Patches">
            {detail.approved_patches.length > 0 ? (
              <>
                <div className="bl-patch-compliance">
                  Compliance level: <span className="bl-badge" style={badgeStyle}>{detail.approved_patches_compliance_level}</span>
                </div>
                <div className="bl-chip-list">
                  {detail.approved_patches.map(p => <span key={p} className="bl-chip">{p}</span>)}
                </div>
              </>
            ) : (
              <p className="bl-empty">None — all approvals handled by rules</p>
            )}
          </Section>

          {/* Rejected Patches */}
          <Section title="Rejected Patches">
            {detail.rejected_patches.length > 0 ? (
              <>
                <div className="bl-reject-action">Action: <strong>{detail.rejected_patches_action.replace(/_/g, " ")}</strong></div>
                <div className="bl-chip-list">
                  {detail.rejected_patches.map(p => (
                    <span key={p} className="bl-chip bl-chip-reject">{p}</span>
                  ))}
                </div>
              </>
            ) : (
              <p className="bl-empty">No rejected patches</p>
            )}
          </Section>
        </div>

        {/* Right column — Approval Rules */}
        <div className="bl-col">
          <Section title={`Approval Rules (${detail.approval_rules.length})`}>
            {detail.approval_rules.length > 0 ? (
              <div className="bl-rules-list">
                {detail.approval_rules.map((rule, i) => (
                  <RuleCard key={i} rule={rule} index={i} />
                ))}
              </div>
            ) : (
              <p className="bl-empty">No approval rules defined</p>
            )}
          </Section>
        </div>
      </div>
    </div>
  );
}
