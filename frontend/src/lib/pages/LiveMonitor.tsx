import { useState, useEffect, useRef } from "react";
import { invoke, listen } from "../wails";
import type { MaintenanceWindow, PatchRunStatus, InstancePatchStatus } from "../types";
import Dropdown from "../components/Dropdown";
import DrawerPanel from "../components/DrawerPanel";
import StatusIndicator from "../components/StatusIndicator";
import InfoSheet from "../components/InfoSheet";

interface Props {
  connected?: boolean;
  demoMode?: boolean;
  autoStartWindowId?: string;
}


function demoOutput(inst: InstancePatchStatus): string {
  if (inst.status === "PENDING") return "(waiting to start)";
  if (inst.detail.startsWith("Running AWS-RunPowerShellScript"))
    return `Invoke-Command started\nChecking disk space... OK (42 GB free)\nChecking services... OK\nPre-check passed.`;
  if (inst.detail.startsWith("Running AWS-RunPatchBaseline"))
    return `Starting AWS-RunPatchBaseline\nScanning for missing patches...\nFound applicable patches\nDownloading updates...\nInstalling patches...\nReboot required, rebooting now...`;
  if (inst.status === "FAILED")
    return `Running AWS-RunPatchBaseline\nPatches installed, initiating reboot...\nWaiting for instance to come back online...\nERROR: Instance did not respond within 900 seconds\nStatus: FAILED — Reboot timed out after 900s`;
  if (inst.status === "SUCCESS" && inst.detail.includes("patches installed"))
    return `AWS-RunPatchBaseline complete\n${inst.detail}\nAll services verified healthy\nPost-check passed.`;
  return inst.detail || "(no output)";
}

export default function LiveMonitor({ connected = false, demoMode = false, autoStartWindowId = "" }: Props) {
  const [windows, setWindows] = useState<MaintenanceWindow[]>([]);
  const [selectedWindowId, setSelectedWindowId] = useState("");
  const [monitoring, setMonitoring] = useState(false);
  const [status, setStatus] = useState<PatchRunStatus | null>(null);
  const [error, setError] = useState("");
  const [drawerInst, setDrawerInst] = useState<InstancePatchStatus | null>(null);
  const [cmdOutput, setCmdOutput] = useState<string | null>(null);
  const [loadingOutput, setLoadingOutput] = useState(false);
  const outputRef = useRef<HTMLPreElement>(null);

  useEffect(() => {
    if (connected || demoMode) loadWindows();
  }, [connected, demoMode]);

  // Auto-select and start monitoring when navigated from the global banner
  useEffect(() => {
    if (!autoStartWindowId || monitoring) return;
    setSelectedWindowId(autoStartWindowId);
  }, [autoStartWindowId]);

  // Once the window is selected and windows are loaded, auto-start
  useEffect(() => {
    if (!autoStartWindowId || monitoring || !selectedWindowId || windows.length === 0) return;
    if (selectedWindowId !== autoStartWindowId) return;
    setError("");
    setStatus(null);
    setDrawerInst(null);
    setCmdOutput(null);
    invoke("start_patch_monitor", { windowId: autoStartWindowId })
      .then(() => setMonitoring(true))
      .catch((e) => setError(`${e}`));
  }, [selectedWindowId, windows]);

  useEffect(() => {
    const unlisten = listen<PatchRunStatus>("patch-run-status", (data) => {
      setStatus(data);
      setDrawerInst(prev => {
        if (!prev) return prev;
        const updated = data.instance_statuses.find(i => i.instance_id === prev.instance_id);
        return updated ?? prev;
      });
    });
    return () => { unlisten.then(fn => fn()); };
  }, []);

  useEffect(() => {
    if (outputRef.current) outputRef.current.scrollTop = outputRef.current.scrollHeight;
  }, [cmdOutput]);

  async function loadWindows() {
    try {
      setWindows(await invoke<MaintenanceWindow[]>("list_maintenance_windows_cached"));
    } catch (_) {}
  }

  async function startMonitor() {
    if (!selectedWindowId) return;
    setError("");
    setStatus(null);
    setDrawerInst(null);
    setCmdOutput(null);
    try {
      await invoke("start_patch_monitor", { windowId: selectedWindowId });
      setMonitoring(true);
    } catch (e) {
      setError(`${e}`);
    }
  }

  async function stopMonitor() {
    try {
      await invoke("stop_patch_monitor");
      setMonitoring(false);
    } catch (e) {
      setError(`${e}`);
    }
  }

  async function openInst(inst: InstancePatchStatus) {
    setDrawerInst(inst);
    if (demoMode) { setCmdOutput(demoOutput(inst)); return; }
    const match = inst.detail.match(/cmd-[0-9a-f]+/i);
    if (!match) { setCmdOutput(inst.detail || "(no output)"); return; }
    setLoadingOutput(true);
    setCmdOutput(null);
    try {
      setCmdOutput(await invoke<string>("get_command_output", { commandId: match[0], instanceId: inst.instance_id }));
    } catch (e) {
      setCmdOutput(`(failed to load output: ${e})`);
    } finally {
      setLoadingOutput(false);
    }
  }

  const drawerStatus = drawerInst ? <StatusIndicator status={drawerInst.status} /> : undefined;

  return (
    <div className="page">
      <div className="page-header">
        <div className="page-title-row">
          <h2>Live Monitor</h2>
          <InfoSheet title="Live Monitor">
            <h4>What is this page?</h4>
            <p>Real-time monitoring of an active maintenance window execution. Polls AWS for per-instance task status and streams updates as patches are installed.</p>
            <h4>How to use</h4>
            <ul>
              <li>Select a maintenance window from the dropdown and click <strong>Start Monitoring</strong></li>
              <li>The monitor polls every few seconds for task invocation updates</li>
              <li>Click any instance card to see detailed status and output</li>
            </ul>
            <h4>Status indicators</h4>
            <ul>
              <li><strong>Pending</strong> — Waiting for the task to start</li>
              <li><strong>In Progress</strong> — Task is actively running on the instance</li>
              <li><strong>Success</strong> — All steps completed without error</li>
              <li><strong>Failed / Timed Out</strong> — Task encountered an error or exceeded its timeout</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Uses <code>DescribeMaintenanceWindowExecutionTaskInvocations</code> to poll live status.</p>
          </InfoSheet>
        </div>
        {monitoring && (
          <div className="live-indicator">
            <span className="pulse" />
            <span>LIVE</span>
          </div>
        )}
      </div>
      {error && <div className="error-msg">{error}</div>}
      <div className="controls">
        <div className="controls-dropdown">
          <Dropdown
            options={windows.map(w => ({ value: w.window_id, label: `${w.name} (${w.window_id})` }))}
            value={selectedWindowId}
            placeholder="Select a maintenance window..."
            disabled={monitoring}
            onchange={(v) => setSelectedWindowId(v)}
          />
        </div>
        {monitoring ? (
          <button className="btn-danger" onClick={stopMonitor}>Stop Monitoring</button>
        ) : (
          <button className="btn-primary" onClick={startMonitor} disabled={!selectedWindowId || (!connected && !demoMode)}>
            Start Monitoring
          </button>
        )}
      </div>

      {status ? (
        <>
          <div className="status-panel">
            <div className="status-header">
              <StatusIndicator status={status.state} />
              <span className="status-time">{status.timestamp}</span>
            </div>
            {status.message && <p className="status-message">{status.message}</p>}
          </div>
          {status.instance_statuses.length > 0 && (
            <div className="instance-grid" style={{ marginTop: 16 }}>
              {status.instance_statuses.map((inst, idx) => (
                <div
                  key={`${inst.instance_id}-${idx}`}
                  className={`instance-card clickable${drawerInst?.instance_id === inst.instance_id ? " selected" : ""}`}
                  onClick={() => openInst(inst)}
                >
                  <div className="inst-header">
                    <span className="inst-name">{inst.instance_name || inst.instance_id}</span>
                    <StatusIndicator status={inst.status} />
                  </div>
                  {inst.detail && <div className="inst-detail">{inst.detail}</div>}
                </div>
              ))}
            </div>
          )}
        </>
      ) : monitoring ? (
        <div className="placeholder"><div className="spinner" /><p>Waiting for execution data...</p></div>
      ) : (
        <div className="placeholder">
          <p>Select a maintenance window and start monitoring to see live patch run status.</p>
        </div>
      )}

      <DrawerPanel
        open={!!drawerInst}
        onClose={() => setDrawerInst(null)}
        title={drawerInst?.instance_name || drawerInst?.instance_id || ""}
        subtitle={drawerInst?.instance_name ? drawerInst.instance_id : undefined}
        statusBadge={drawerStatus}
      >
        <div className="drawer-output-label">Output</div>
        {loadingOutput ? (
          <div className="drawer-loading"><div className="spinner" /></div>
        ) : (
          <pre className="drawer-output" ref={outputRef}>
            {cmdOutput ?? "(no output)"}
          </pre>
        )}
      </DrawerPanel>
    </div>
  );
}
