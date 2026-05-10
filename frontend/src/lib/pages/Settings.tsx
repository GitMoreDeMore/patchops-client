import { useState, useEffect } from "react";
import { invoke } from "../wails";
import type { AwsSettings, ConnectionInfo, AttentionConfig } from "../types";
import Dropdown from "../components/Dropdown";
import InfoSheet from "../components/InfoSheet";

interface ActionDef {
  service: string;
  action: string;
  description: string;
  risk?: string;
}

interface AllowedActionsConfig {
  version: number;
  categories: Record<string, { description: string; actions: ActionDef[] }>;
}

/** Flatten the categorized config into a simple action list */
function flattenActions(config: AllowedActionsConfig): ActionDef[] {
  const actions: ActionDef[] = [];
  if (config?.categories) {
    for (const cat of Object.values(config.categories)) {
      if (cat.actions) actions.push(...cat.actions);
    }
  }
  return actions;
}

interface Props {
  onConnected: (info: ConnectionInfo, settings: AwsSettings) => void;
  onDemoToggle: (enabled: boolean) => void;
  dark: boolean;
  onDarkToggle: (dark: boolean | ((prev: boolean) => boolean)) => void;
  onLog: (type: string, message: string) => void;
  verbose: boolean;
  onVerboseToggle: (v: boolean) => void;
  onSyncIntervalChange?: () => void;
}

const commonRegions = [
  "us-east-1", "us-east-2", "us-west-1", "us-west-2",
  "eu-west-1", "eu-west-2", "eu-central-1",
  "ap-southeast-1", "ap-southeast-2", "ap-northeast-1",
  "ca-central-1",
];

export default function Settings({ onConnected, onDemoToggle, dark, onDarkToggle, onLog, verbose, onVerboseToggle, onSyncIntervalChange }: Props) {
  const [profiles, setProfiles] = useState<string[]>([]);
  const [selectedProfile, setSelectedProfile] = useState("");
  const [region, setRegion] = useState("us-east-1");
  const [loading, setLoading] = useState(false);
  const [testing, setTesting] = useState(false);
  const [error, setError] = useState("");
  const [connectionInfo, setConnectionInfo] = useState<ConnectionInfo | null>(null);
  const [demoMode, setDemoMode] = useState(false);
  const [togglingDemo, setTogglingDemo] = useState(false);
  const [allActions, setAllActions] = useState<ActionDef[]>([]);
  const [enabledActions, setEnabledActions] = useState<ActionDef[]>([]);
  const [syncInterval, setSyncInterval] = useState(300);
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>(() => {
    try { return JSON.parse(localStorage.getItem("settings-collapsed") || "{}"); } catch { return {}; }
  });
  const [attentionCfg, setAttentionCfg] = useState<AttentionConfig>({
    failed_executions: { enabled: true, lookback_days: 7, threshold: 1 },
    non_compliant: { enabled: true, threshold: 1 },
    failed_patches: { enabled: true, threshold: 1 },
    offline_instances: { enabled: true, threshold: 1 },
  });

  useEffect(() => {
    loadProfiles();
    loadCurrentConfig();
    checkDemoMode();
    loadActions();
    invoke<number>("GetSyncInterval").then(v => setSyncInterval(v)).catch(() => {});
    invoke<AttentionConfig>("get_attention_config").then(c => setAttentionCfg(c)).catch(() => {});
  }, []);

  function isActionEnabled(service: string, action: string): boolean {
    return enabledActions.some(
      a => a.service.toLowerCase() === service.toLowerCase() && a.action.toLowerCase() === action.toLowerCase()
    );
  }

  async function loadActions() {
    try {
      const all = await invoke<ActionDef[]>("get_all_possible_actions");
      const config = await invoke<AllowedActionsConfig>("get_allowed_actions");
      setAllActions(all);
      setEnabledActions(flattenActions(config));
    } catch (_) {}
  }

  async function handleToggle(service: string, action: string, enabled: boolean) {
    try {
      onLog("cmd", `toggle_action: ${service}:${action} → ${enabled ? "enabled" : "disabled"}`);
      const config = await invoke<AllowedActionsConfig>("toggle_action", { service, action, enabled });
      setEnabledActions(flattenActions(config));
      onLog("ok", `${service}:${action} ${enabled ? "enabled" : "disabled"}`);
    } catch (e) {
      onLog("err", `toggle_action failed: ${e}`);
      setError(`${e}`);
    }
  }

  async function checkDemoMode() {
    try {
      setDemoMode(await invoke<boolean>("is_demo_mode"));
    } catch (_) {}
  }

  async function toggleDemo() {
    setTogglingDemo(true);
    setError("");
    try {
      if (demoMode) {
        onLog("cmd", "disable_demo_mode");
        await invoke("disable_demo_mode");
        setDemoMode(false);
        onDemoToggle(false);
        onLog("ok", "Demo mode disabled");
      } else {
        onLog("cmd", "enable_demo_mode");
        await invoke("enable_demo_mode");
        setDemoMode(true);
        onDemoToggle(true);
        onLog("ok", "Demo mode enabled");
      }
    } catch (e) {
      onLog("err", `Demo toggle failed: ${e}`);
      setError(`${e}`);
    } finally {
      setTogglingDemo(false);
    }
  }

  async function loadProfiles() {
    try {
      setProfiles(await invoke<string[]>("list_aws_profiles"));
    } catch (e) {
      console.error("Failed to load profiles:", e);
    }
  }

  async function loadCurrentConfig() {
    try {
      const config = await invoke<AwsSettings>("get_aws_config");
      setSelectedProfile(config.profile || "");
      setRegion(config.region);
    } catch (_) {}
  }

  async function connect() {
    setLoading(true);
    setError("");
    setConnectionInfo(null);
    try {
      onLog("cmd", `set_aws_config: profile=${selectedProfile || "default"} region=${region}`);
      const info = await invoke<ConnectionInfo>("set_aws_config", {
        profile: selectedProfile || null,
        region,
      });
      setConnectionInfo(info);
      onConnected(info, { profile: selectedProfile || null, region });
      onLog("ok", `Connected — Account: ${info.account_id} (${info.arn})`);
    } catch (e) {
      onLog("err", `set_aws_config failed: ${e}`);
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }

  async function testConn() {
    setTesting(true);
    setError("");
    try {
      onLog("cmd", "test_connection");
      const info = await invoke<ConnectionInfo>("test_connection");
      setConnectionInfo(info);
      onLog("ok", `test_connection OK — ${info.arn}`);
    } catch (e) {
      onLog("err", `test_connection failed: ${e}`);
      setError(`${e}`);
    } finally {
      setTesting(false);
    }
  }

  function updateAttention(key: keyof AttentionConfig, patch: Partial<AttentionConfig[keyof AttentionConfig]>) {
    const next = { ...attentionCfg, [key]: { ...attentionCfg[key], ...patch } };
    setAttentionCfg(next);
    invoke("set_attention_config", { cfg: next }).catch(() => {});
  }

  function toggleSection(key: string) {
    setCollapsed(prev => {
      const next = { ...prev, [key]: !prev[key] };
      localStorage.setItem("settings-collapsed", JSON.stringify(next));
      return next;
    });
  }

  return (
    <div className="settings-page">
      <div className="page-title-row">
        <h2>Settings</h2>
        <InfoSheet title="Settings">
          <h4>AWS Configuration</h4>
          <p>Connect PatchOps to your AWS account by selecting an AWS CLI profile and region. The profile must have permissions to call SSM, EC2, Resource Groups, and STS APIs.</p>
          <h4>Background sync</h4>
          <p>PatchOps periodically refreshes data from AWS. You can adjust the sync interval or trigger a manual sync. The "Last synced" timestamp shows when data was last pulled.</p>
          <h4>API Gateway</h4>
          <p>The gateway controls which AWS API calls PatchOps is allowed to make. Toggle individual actions on/off to restrict the application's access. Read-only actions are enabled by default.</p>
          <h4>Demo mode</h4>
          <p>Enables sample data so you can explore PatchOps without an AWS connection. All pages will show realistic demo data.</p>
        </InfoSheet>
      </div>

      {/* ── Connection ── */}
      <section className="settings-card">
        <button className="settings-card-header" onClick={() => toggleSection("connection")}>
          <h3>AWS Connection</h3>
          <svg className={`settings-chevron${collapsed.connection ? " collapsed" : ""}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="6 9 12 15 18 9"/></svg>
        </button>
        {!collapsed.connection && (
          <div className="settings-card-body">
            <div className="form-section">
              <label className="form-label">AWS Profile</label>
              <Dropdown
                options={[
                  { value: "", label: "Default (credential chain)" },
                  ...profiles.map(p => ({ value: p, label: p })),
                ]}
                value={selectedProfile}
                placeholder="Select profile..."
                onchange={setSelectedProfile}
              />
            </div>
            <div className="form-section">
              <label className="form-label">Region</label>
              <Dropdown
                options={commonRegions.map(r => ({ value: r, label: r }))}
                value={region}
                onchange={setRegion}
              />
            </div>
            {error && <div className="error-msg">{error}</div>}
            {connectionInfo && (
              <div className="connection-info">
                <div className="info-row">
                  <span className="info-label">Account:</span>
                  <span className="info-value">{connectionInfo.account_id}</span>
                </div>
                <div className="info-row">
                  <span className="info-label">ARN:</span>
                  <span className="info-value">{connectionInfo.arn}</span>
                </div>
              </div>
            )}
            <div className="form-actions">
              <button className="btn-primary" onClick={connect} disabled={loading}>
                {loading ? "Connecting..." : "Connect"}
              </button>
              <button className="btn-secondary" onClick={testConn} disabled={testing}>
                {testing ? "Testing..." : "Test Connection"}
              </button>
            </div>
            <div className="settings-hint">
              <strong>Credential sources:</strong>
              <ul>
                <li>Environment variables (<code>AWS_ACCESS_KEY_ID</code>, <code>AWS_SECRET_ACCESS_KEY</code>)</li>
                <li>AWS credentials file (<code>~/.aws/credentials</code>)</li>
                <li>SSO via cached tokens — <code>aws sso login --profile name</code></li>
              </ul>
            </div>
          </div>
        )}
      </section>

      {/* ── Preferences ── */}
      <section className="settings-card">
        <button className="settings-card-header" onClick={() => toggleSection("preferences")}>
          <h3>Preferences</h3>
          <svg className={`settings-chevron${collapsed.preferences ? " collapsed" : ""}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="6 9 12 15 18 9"/></svg>
        </button>
        {!collapsed.preferences && (
          <div className="settings-card-body">
            <div className="settings-rows">
              <div className="settings-row">
                <span className="settings-row-label">Theme</span>
                <div className="theme-toggle">
                  <button className={`theme-option${!dark ? " active" : ""}`} onClick={() => onDarkToggle(false)}>Light</button>
                  <button className={`theme-option${dark ? " active" : ""}`} onClick={() => onDarkToggle(true)}>Dark</button>
                </div>
              </div>
              <div className="settings-row">
                <span className="settings-row-label">Background sync interval</span>
                <Dropdown
                  options={[
                    { value: "60", label: "1 minute" },
                    { value: "120", label: "2 minutes" },
                    { value: "300", label: "5 minutes" },
                    { value: "600", label: "10 minutes" },
                    { value: "900", label: "15 minutes" },
                    { value: "1800", label: "30 minutes" },
                  ]}
                  value={String(syncInterval)}
                  onchange={(v) => {
                    const secs = parseInt(v, 10);
                    setSyncInterval(secs);
                    invoke("SetSyncInterval", { seconds: secs }).then(() => {
                      onSyncIntervalChange?.();
                    }).catch(() => {});
                  }}
                />
              </div>
              <div className="settings-row">
                <span className="settings-row-label">Verbose console logging</span>
                <label className="toggle-label">
                  <input type="checkbox" className="toggle-input" checked={verbose} onChange={() => onVerboseToggle(!verbose)} />
                  <span className="toggle-switch" />
                </label>
              </div>
              <div className="settings-row">
                <span className="settings-row-label">Demo mode</span>
                <label className="toggle-label">
                  <input type="checkbox" className="toggle-input" checked={demoMode} disabled={togglingDemo} onChange={toggleDemo} />
                  <span className="toggle-switch" />
                </label>
              </div>
            </div>
          </div>
        )}
      </section>

      {/* ── Needs Attention ── */}
      <section className="settings-card">
        <button className="settings-card-header" onClick={() => toggleSection("alerts")}>
          <h3>Dashboard Alerts</h3>
          <svg className={`settings-chevron${collapsed.alerts ? " collapsed" : ""}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="6 9 12 15 18 9"/></svg>
        </button>
        {!collapsed.alerts && (
          <div className="settings-card-body">
            <p className="settings-card-desc">Choose which categories appear in the Needs Attention section and when they trigger.</p>
            <div className="actions-list">
              {([
                { key: "failed_executions" as const, label: "Failed Executions", desc: "Maintenance window runs that ended in failure", hasLookback: true },
                { key: "non_compliant" as const, label: "Non-Compliant Instances", desc: "Instances missing patches from their assigned baseline", hasLookback: false },
                { key: "failed_patches" as const, label: "Failed Patch Installs", desc: "Instances where one or more patches failed to install", hasLookback: false },
                { key: "offline_instances" as const, label: "Offline Instances", desc: "Stopped instances or unreachable SSM agents", hasLookback: false },
              ]).map(cat => {
                const cfg = attentionCfg[cat.key];
                return (
                  <div key={cat.key} className={`action-row${!cfg.enabled ? " action-row-disabled" : ""}`}>
                    <label className="toggle-label">
                      <input type="checkbox" className="toggle-input" checked={cfg.enabled} onChange={() => updateAttention(cat.key, { enabled: !cfg.enabled })} />
                      <span className="toggle-switch" />
                    </label>
                    <div className="action-info">
                      <div className="action-name"><span className="action-action">{cat.label}</span></div>
                      <div className="action-desc">{cat.desc}</div>
                    </div>
                    {cfg.enabled && (
                      <div className="attention-cfg-controls">
                        {cat.hasLookback && (
                          <div className="attention-cfg-field">
                            <span className="attention-cfg-field-label">Lookback</span>
                            <Dropdown
                              options={[
                                { value: "3", label: "3 days" },
                                { value: "7", label: "7 days" },
                                { value: "14", label: "14 days" },
                                { value: "30", label: "30 days" },
                                { value: "60", label: "60 days" },
                                { value: "90", label: "90 days" },
                              ]}
                              value={String(cfg.lookback_days || 7)}
                              onchange={(v) => updateAttention(cat.key, { lookback_days: parseInt(v, 10) })}
                            />
                          </div>
                        )}
                        <div className="attention-cfg-field">
                          <span className="attention-cfg-field-label">Min count</span>
                          <Dropdown
                            options={[
                              { value: "1", label: "1" },
                              { value: "2", label: "2" },
                              { value: "3", label: "3" },
                              { value: "5", label: "5" },
                              { value: "10", label: "10" },
                            ]}
                            value={String(cfg.threshold)}
                            onchange={(v) => updateAttention(cat.key, { threshold: parseInt(v, 10) })}
                          />
                        </div>
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </section>

      {/* ── API Gateway ── */}
      <section className="settings-card">
        <button className="settings-card-header" onClick={() => toggleSection("gateway")}>
          <h3>API Gateway</h3>
          <svg className={`settings-chevron${collapsed.gateway ? " collapsed" : ""}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="6 9 12 15 18 9"/></svg>
        </button>
        {!collapsed.gateway && (
          <div className="settings-card-body">
            <p className="settings-card-desc">
              Toggle which AWS API calls PatchOps is allowed to make. Disabled actions are blocked before reaching AWS.
            </p>
            {allActions.length === 0 ? (
              <p className="settings-card-desc">Loading...</p>
            ) : (
              <div className="actions-list">
                {allActions.map(act => {
                  const enabled = isActionEnabled(act.service, act.action);
                  return (
                    <div key={`${act.service}-${act.action}`} className={`action-row${!enabled ? " action-row-disabled" : ""}`}>
                      <label className="toggle-label">
                        <input
                          type="checkbox"
                          className="toggle-input"
                          checked={enabled}
                          onChange={() => handleToggle(act.service, act.action, !enabled)}
                        />
                        <span className="toggle-switch" />
                      </label>
                      <div className="action-info">
                        <div className="action-name">
                          <span className="action-service">{act.service}</span>
                          <span className="action-action">{act.action}</span>
                        </div>
                        <div className="action-desc">{act.description}</div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        )}
      </section>
    </div>
  );
}
