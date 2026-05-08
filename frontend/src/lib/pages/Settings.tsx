import { useState, useEffect } from "react";
import { invoke } from "../wails";
import type { AwsSettings, ConnectionInfo } from "../types";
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

  useEffect(() => {
    loadProfiles();
    loadCurrentConfig();
    checkDemoMode();
    loadActions();
    invoke<number>("GetSyncInterval").then(v => setSyncInterval(v)).catch(() => {});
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

  return (
    <div className="settings-page">
      <div className="page-title-row" style={{ marginBottom: 24 }}>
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

      <div className="demo-section">
        <h3>Appearance</h3>
        <div className="appearance-row">
          <span className="appearance-label">Theme</span>
          <div className="theme-toggle">
            <button
              className={`theme-option${!dark ? " active" : ""}`}
              onClick={() => onDarkToggle(false)}
            >Light</button>
            <button
              className={`theme-option${dark ? " active" : ""}`}
              onClick={() => onDarkToggle(true)}
            >Dark</button>
          </div>
        </div>
        <div className="appearance-row" style={{ marginTop: 12 }}>
          <span className="appearance-label">Verbose console logging</span>
          <button
            className={`theme-option${verbose ? " active" : ""}`}
            style={{ borderRadius: 6, border: "1px solid var(--border)" }}
            onClick={() => onVerboseToggle(!verbose)}
          >{verbose ? "On" : "Off"}</button>
        </div>
        <div className="appearance-row" style={{ marginTop: 12 }}>
          <span className="appearance-label">Background sync interval</span>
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
      </div>

      <div className="demo-section">
        <h3>Demo Mode</h3>
        <p className="demo-desc">
          Load sample data to explore the app without an AWS connection.
          {demoMode && " All pages will show demo data."}
        </p>
        <button
          className={demoMode ? "btn-danger" : "btn-demo"}
          onClick={toggleDemo}
          disabled={togglingDemo}
        >
          {togglingDemo ? "Loading..." : demoMode ? "Disable Demo Mode" : "Enable Demo Mode"}
        </button>
      </div>

      <div className="actions-section">
        <h3>Allowed AWS API Actions</h3>
        <p className="actions-desc">
          Toggle which AWS API calls PatchOps is allowed to make. Disabled actions will be blocked before reaching AWS.
          Changes are saved to <code>allowed_actions.json</code>.
        </p>
        {allActions.length === 0 ? (
          <p className="actions-desc">Loading...</p>
        ) : (
          <div className="actions-list">
            {allActions.map(act => {
              const enabled = isActionEnabled(act.service, act.action);
              return (
                <div key={`${act.service}-${act.action}`} className="action-row">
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

      <div className="help-section">
        <h3>Credential Sources</h3>
        <ul>
          <li>Environment variables (<code>AWS_ACCESS_KEY_ID</code>, <code>AWS_SECRET_ACCESS_KEY</code>)</li>
          <li>AWS credentials file (<code>~/.aws/credentials</code>)</li>
          <li>SSO via cached tokens (run <code>aws sso login --profile &lt;name&gt;</code> first)</li>
        </ul>
      </div>
    </div>
  );
}
