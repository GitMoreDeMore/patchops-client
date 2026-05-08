import { useState, useEffect, useRef } from "react";
import { invoke, listen, appWindow } from "./lib/wails";
import type { TabId, ConnectionInfo, AwsSettings } from "./lib/types";
import Sidebar from "./lib/components/Sidebar";
import StatusBar from "./lib/components/StatusBar";
import ErrorBanner from "./lib/components/ErrorBanner";
import ConsolePanel from "./lib/components/ConsolePanel";
import SearchBar from "./lib/components/SearchBar";
import FleetDashboard from "./lib/pages/FleetDashboard";
import BaselineDetail from "./lib/pages/BaselineDetail";
import ServerDetail from "./lib/pages/ServerDetail";
import PatchBaselines from "./lib/pages/PatchBaselines";
import ResourceGroups from "./lib/pages/ResourceGroups";
import PatchCompliance from "./lib/pages/PatchCompliance";
import MaintenanceWindows from "./lib/pages/MaintenanceWindows";
import WindowDetail from "./lib/pages/WindowDetail";
import ExecutionHistory from "./lib/pages/ExecutionHistory";
import LiveMonitor from "./lib/pages/LiveMonitor";
import Settings from "./lib/pages/Settings";
import PatchingCalendar from "./lib/pages/PatchingCalendar";
import RelationshipGraph from "./lib/pages/RelationshipGraph";
import PatchPreview from "./lib/pages/PatchPreview";
import SSMDocuments from "./lib/pages/SSMDocuments";
import DocumentDetail from "./lib/pages/DocumentDetail";
import GlobalNotificationBar from "./lib/components/GlobalNotificationBar";
import Breadcrumb from "./lib/components/Breadcrumb";
import type { GlobalNotification } from "./lib/notifications";

type LogEntry = { timestamp: string; type: string; message: string };

export default function App() {
  const [activeTab, setActiveTab] = useState<TabId>("dashboard");
  const [dark, setDark] = useState(() => window.matchMedia("(prefers-color-scheme: dark)").matches);
  const [connected, setConnected] = useState(false);
  const [demoMode, setDemoMode] = useState(false);
  const [accountId, setAccountId] = useState("");
  const [region, setRegion] = useState("");
  const [profile, setProfile] = useState("");
  const [error, setError] = useState("");
  const [consoleVisible, setConsoleVisible] = useState(false);
  const [consoleLogs, setConsoleLogs] = useState<LogEntry[]>([]);
  const [syncing, setSyncing] = useState(false);
  const [lastSynced, setLastSynced] = useState("");
  const [syncProgress, setSyncProgress] = useState("");
  const [sidebarWidth, setSidebarWidth] = useState(200);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [consoleHeight, setConsoleHeight] = useState(180);
  const [resizingSidebar, setResizingSidebar] = useState(false);
  const [resizingConsole, setResizingConsole] = useState(false);
  const [selectedInstanceId, setSelectedInstanceId] = useState("");
  const [selectedBaselineId, setSelectedBaselineId] = useState("");
  const [selectedWindowId, setSelectedWindowId] = useState("");
  const [selectedDocumentName, setSelectedDocumentName] = useState("");
  const [expandId, setExpandId] = useState<string | undefined>(undefined);
  const [execWindowId, setExecWindowId] = useState("");
  const [execExecutionId, setExecExecutionId] = useState("");
  const [execNavGen, setExecNavGen] = useState(0);
  const [autoStartMonitorWindowId, setAutoStartMonitorWindowId] = useState("");
  const [globalNotifs, setGlobalNotifs] = useState<GlobalNotification[]>([]);
  const [isMaximized, setIsMaximized] = useState(false);
  const [platform, setPlatform] = useState("windows");
  const [detailLabel, setDetailLabel] = useState("");
  const [verbose, setVerbose] = useState(() => localStorage.getItem("verbose_logging") === "true");

  function setGlobalNotif(notif: GlobalNotification) {
    setGlobalNotifs(prev => {
      const without = prev.filter(n => n.id !== notif.id);
      return [...without, notif];
    });
  }

  function clearGlobalNotif(id: string) {
    setGlobalNotifs(prev => prev.filter(n => n.id !== id));
  }

  function verboseLog(type: string, message: string) {
    if (type === "err" || verbose) addLog(type, message);
  }

  const syncTimerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const connectedRef = useRef(false);
  const demoModeRef = useRef(false);
  const verboseRef = useRef(verbose);

  useEffect(() => { connectedRef.current = connected; }, [connected]);
  useEffect(() => { demoModeRef.current = demoMode; }, [demoMode]);
  useEffect(() => { verboseRef.current = verbose; }, [verbose]);

  function addLog(type: string, message: string) {
    const timestamp = new Date().toLocaleTimeString("en-US", {
      hour12: false, hour: "2-digit", minute: "2-digit", second: "2-digit",
    });
    setConsoleLogs(prev => [...prev.slice(-500), { timestamp, type, message }]);
  }

  // Apply dark mode
  useEffect(() => {
    document.documentElement.setAttribute("data-theme", dark ? "dark" : "light");
    document.documentElement.setAttribute("data-platform", platform);
  }, [dark, platform]);

  // Detect platform for native window controls
  useEffect(() => {
    invoke<string>("GetPlatform").then(setPlatform).catch(() => {});
  }, []);

  // Mount: event listeners + startup checks
  useEffect(() => {
    const unlistenSync = listen<any>("sync-status", (s) => {
      setSyncing(s.state === "syncing");
      if (s.last_synced && s.sync_type === "bulk") setLastSynced(s.last_synced);
      setSyncProgress(s.progress);
      if (s.state === "syncing") addLog("cmd", `Sync: ${s.progress}`);
      else if (s.state === "done") addLog("ok", "Background sync complete");
      else if (s.state === "error") addLog("err", `Sync error: ${s.message}`);
    });

    const unlistenApi = listen<any>("api-call", (payload) => {
      if (!verboseRef.current) return;
      const { service, action, allowed, detail } = payload;
      const label = detail ? `${service}:${action} [${detail}]` : `${service}:${action}`;
      if (allowed) {
        addLog("cmd", label);
      } else {
        addLog("err", `BLOCKED ${label}`);
      }
    });

    const unlistenSyncErr = listen<any>("sync-error", (payload) => {
      addLog("err", `${payload.service}:${payload.action} — ${payload.error}`);
    });

    invoke<string | null>("GetLastSynced").then(ts => {
      if (ts) setLastSynced(ts);
    }).catch(() => {});

    const unlistenPatch = listen<any>("patch-run-status", (p) => {
      addLog("event", `[${p.state}] ${p.message}`);
      if (p.instance_statuses?.length) {
        for (const inst of p.instance_statuses) {
          addLog("event", `  ${inst.instance_name || inst.instance_id}: ${inst.status} ${inst.detail}`);
        }
      }
      // Global notification: show while active, clear when done
      if (p.state === "running" || p.state === "starting" || p.state === "in_progress" || p.state === "polling") {
        setGlobalNotif({
          id: "patch-running",
          severity: "warning",
          message: "Patching is in progress.",
          actionLabel: "View Live Monitor",
          onAction: () => setActiveTab("live-monitor"),
        });
      } else if (p.state === "done" || p.state === "error" || p.state === "stopped" || p.state === "completed") {
        clearGlobalNotif("patch-running");
      }
    });

    invoke<boolean>("IsDemoMode").then(enabled => {
      if (enabled) {
        setDemoMode(true);
        setConnected(true);
        setAccountId("123456789012");
        setRegion("us-east-1");
        setProfile("demo");
        addLog("ok", "Demo mode active — using sample data");
      }
    }).catch(() => {});

    return () => {
      unlistenSync.then(fn => fn());
      unlistenPatch.then(fn => fn());
      unlistenApi.then(fn => fn());
      unlistenSyncErr.then(fn => fn());
    };
  }, []);

  // Poll for an active MW execution window so banner shows on all pages
  useEffect(() => {
    if (!connected && !demoMode) return;
    const check = async () => {
      try {
        const result = await invoke<[string, string] | null>("GetActiveWindowName");
        if (result) {
          const [windowId, windowName] = result;
          setAutoStartMonitorWindowId(windowId);
          setGlobalNotif({
            id: "patch-running",
            severity: "warning",
            message: `"${windowName}" maintenance window is currently running.`,
            actionLabel: "View Live Monitor",
            onAction: () => setActiveTab("live-monitor"),
          });
        } else {
          setAutoStartMonitorWindowId("");
          clearGlobalNotif("patch-running");
        }
      } catch { /* ignore */ }
    };
    check();
    const id = setInterval(check, 30000);
    return () => clearInterval(id);
  }, [connected, demoMode]);

  function handleConnected(info: ConnectionInfo, settings: AwsSettings) {
    connectedRef.current = true;
    demoModeRef.current = false;
    setConnected(true);
    setDemoMode(false);
    setAccountId(info.account_id);
    setRegion(settings.region);
    setProfile(settings.profile || "default");
    addLog("ok", `Connected to AWS account ${info.account_id} (${settings.region})`);
    invoke("StartBackgroundSync").catch(e => addLog("err", `Sync failed to start: ${e}`));
    startPeriodicSync();
  }

  async function startPeriodicSync() {
    if (syncTimerRef.current) clearInterval(syncTimerRef.current);
    const interval = await invoke<number>("GetSyncInterval").catch(() => 300);
    console.log(`[sync] Background sync interval set to ${interval}s (${Math.round(interval / 60)}m)`);
    syncTimerRef.current = setInterval(() => {
      if (connectedRef.current && !demoModeRef.current) {
        console.log("[sync] Periodic bulk sync triggered");
        invoke("SyncNow").catch(() => {});
      }
    }, interval * 1000);
  }

  function handleSyncNow() {
    if (!connected || demoMode) return;
    invoke("SyncNow").catch(e => addLog("err", `Sync failed: ${e}`));
  }

  function handleDemoToggle(enabled: boolean) {
    demoModeRef.current = enabled;
    connectedRef.current = enabled;
    setDemoMode(enabled);
    setConnected(enabled);
    if (enabled) {
      setAccountId("123456789012");
      setRegion("us-east-1");
      setProfile("demo");
      setActiveTab("dashboard");
      addLog("ok", "Demo mode enabled — sample data loaded");
    } else {
      setAccountId("");
      setRegion("");
      setProfile("");
      addLog("ok", "Demo mode disabled — data cleared");
    }
  }

  // Map detail tabs to their parent sidebar tab
  const PARENT_TAB: Record<string, TabId> = {
    "server-detail": "compliance",
    "baseline-detail": "baselines",
    "document-detail": "documents",
    "window-detail": "maintenance-windows",
  };

  const PARENT_LABEL: Record<string, string> = {
    "compliance": "Compliance",
    "baselines": "Baselines",
    "documents": "Documents",
    "maintenance-windows": "Maint. Windows",
    "dashboard": "Fleet",
  };

  function navigate(tab: TabId, context?: any) {
    if (tab === "server-detail" && context?.instanceId) {
      setSelectedInstanceId(context.instanceId);
      setDetailLabel(context.instanceName || context.instanceId);
    }
    if (tab === "baseline-detail" && context?.baselineId) {
      setSelectedBaselineId(context.baselineId);
      setDetailLabel(context.baselineName || context.baselineId);
    }
    if (tab === "document-detail" && context?.documentName) {
      setSelectedDocumentName(context.documentName);
      setDetailLabel(context.documentName);
    }
    if (tab === "window-detail" && context?.windowId) {
      setSelectedWindowId(context.windowId);
      setDetailLabel(context.windowName || context.windowId);
    }
    if (tab === "executions" && context?.windowId) {
      setExecWindowId(context.windowId);
      setExecExecutionId(context.executionId || "");
      setExecNavGen(g => g + 1);
    }
    setExpandId(context?.expandId);
    setActiveTab(tab);
    addLog("cmd", `navigate → ${tab}${context?.instanceId ? ` (${context.instanceId})` : context?.expandId ? ` [expand: ${context.expandId}]` : ""}`);
  }

  const effectiveSidebarWidth = sidebarCollapsed ? 48 : sidebarWidth;

  function startSidebarResize(e: React.MouseEvent) {
    if (sidebarCollapsed) return;
    e.preventDefault();
    setResizingSidebar(true);
    const startX = e.clientX;
    const startW = sidebarWidth;
    function onMove(ev: MouseEvent) {
      setSidebarWidth(Math.max(140, Math.min(360, startW + (ev.clientX - startX))));
    }
    function onUp() {
      setResizingSidebar(false);
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    }
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  }

  function startConsoleResize(e: React.MouseEvent) {
    e.preventDefault();
    setResizingConsole(true);
    const startY = e.clientY;
    const startH = consoleHeight;
    function onMove(ev: MouseEvent) {
      setConsoleHeight(Math.max(80, Math.min(500, startH - (ev.clientY - startY))));
    }
    function onUp() {
      setResizingConsole(false);
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    }
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  }

  return (
    <div className={`app-layout${resizingSidebar || resizingConsole ? " resizing" : ""}`}>
      <header className="top-bar" onDoubleClick={() => { appWindow.toggleMaximize(); setIsMaximized(m => !m); }}>
        {platform !== "darwin" && (
          <div className="top-brand" style={{ width: effectiveSidebarWidth }}>
            <svg className="brand-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>
              <path d="M9 12l2 2 4-4"/>
            </svg>
            {!sidebarCollapsed && <span className="brand-name">PatchOps</span>}
          </div>
        )}
        <SearchBar onNavigate={navigate} />
        <div className="top-content">
          <div className="top-left"></div>
          <div className="top-right"></div>
          {platform === "windows" && <div className="window-controls" onDoubleClick={e => e.stopPropagation()}>
            <button className="wc-btn wc-minimize" onClick={() => appWindow.minimize()} title="Minimize">
              <svg width="10" height="1" viewBox="0 0 10 1"><rect width="10" height="1" fill="currentColor"/></svg>
            </button>
            <button className="wc-btn wc-maximize" onClick={() => { appWindow.toggleMaximize(); setIsMaximized(m => !m); }} title={isMaximized ? "Restore" : "Maximize"}>
              {isMaximized ? (
                <svg width="10" height="10" viewBox="0 0 10 10">
                  <rect x="0.5" y="0.5" width="7" height="7" fill="none" stroke="currentColor" strokeWidth="1"/>
                  <rect x="2.5" y="2.5" width="7" height="7" fill="var(--bg-primary, #1a1a2e)" stroke="currentColor" strokeWidth="1"/>
                </svg>
              ) : (
                <svg width="10" height="10" viewBox="0 0 10 10"><rect x="0.5" y="0.5" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="1"/></svg>
              )}
            </button>
            <button className="wc-btn wc-close" onClick={() => appWindow.close()} title="Close">
              <svg width="10" height="10" viewBox="0 0 10 10"><line x1="0" y1="0" x2="10" y2="10" stroke="currentColor" strokeWidth="1.2"/><line x1="10" y1="0" x2="0" y2="10" stroke="currentColor" strokeWidth="1.2"/></svg>
            </button>
          </div>}
        </div>
      </header>

      <div className="body">
        <div className="app-sidebar" style={{ width: effectiveSidebarWidth }}>
          <Sidebar
            activeTab={PARENT_TAB[activeTab] || activeTab}
            onNavigate={navigate}
            demoMode={demoMode}
            headerless={platform !== "darwin"}
            collapsed={sidebarCollapsed}
            onToggleCollapse={() => setSidebarCollapsed(c => !c)}
          />
          <div className="resize-handle-v" onMouseDown={startSidebarResize} />
        </div>

        <div className="main-area">
          {error && <ErrorBanner error={error} onDismiss={() => setError("")} />}
          <GlobalNotificationBar notifications={globalNotifs} />
          <div className={`content${activeTab === "calendar" ? " content-calendar" : ""}`}>
            {PARENT_TAB[activeTab] && (
              <Breadcrumb items={[
                { label: PARENT_LABEL[PARENT_TAB[activeTab]] || PARENT_TAB[activeTab], onClick: () => navigate(PARENT_TAB[activeTab]) },
                { label: detailLabel || activeTab },
              ]} />
            )}
            {activeTab === "dashboard" && <FleetDashboard connected={connected} onNavigate={navigate} />}
            {activeTab === "server-detail" && <ServerDetail instanceId={selectedInstanceId} onNavigate={navigate} />}
            {activeTab === "baseline-detail" && <BaselineDetail baselineId={selectedBaselineId} />}
            {activeTab === "baselines" && <PatchBaselines connected={connected} onNavigate={navigate} />}
            {activeTab === "documents" && <SSMDocuments connected={connected} onNavigate={navigate} />}
            {activeTab === "document-detail" && <DocumentDetail documentName={selectedDocumentName} />}
            {activeTab === "resource-groups" && <ResourceGroups connected={connected} onNavigate={navigate} expandId={expandId} />}
            {activeTab === "compliance" && <PatchCompliance connected={connected} onNavigate={navigate} />}
            {activeTab === "maintenance-windows" && <MaintenanceWindows connected={connected} onNavigate={navigate} />}
            {activeTab === "window-detail" && <WindowDetail windowId={selectedWindowId} onNavigate={navigate} />}
            {activeTab === "executions" && <ExecutionHistory key={execNavGen} connected={connected} defaultWindowId={execWindowId} defaultExecutionId={execExecutionId} />}
            {activeTab === "live-monitor" && <LiveMonitor connected={connected} demoMode={demoMode} autoStartWindowId={autoStartMonitorWindowId} />}
            {activeTab === "calendar" && (
              <PatchingCalendar
                onNavigateToExecution={(windowId) => { setExecWindowId(windowId); setActiveTab("executions"); setTimeout(() => setExecWindowId(""), 100); }}
                onNavigateToWindow={(windowId, windowName) => { navigate("window-detail", { windowId, windowName }); }}
              />
            )}
            {activeTab === "relationship-graph" && <RelationshipGraph onNavigate={navigate} />}
            {activeTab === "patch-preview" && <PatchPreview connected={connected} onNavigate={navigate} />}
            {activeTab === "settings" && <Settings onConnected={handleConnected} onDemoToggle={handleDemoToggle} dark={dark} onDarkToggle={setDark} onLog={verboseLog} verbose={verbose} onVerboseToggle={(v) => { setVerbose(v); localStorage.setItem("verbose_logging", String(v)); }} onSyncIntervalChange={startPeriodicSync} />}
          </div>
          <ConsolePanel
            logs={consoleLogs}
            visible={consoleVisible}
            onToggle={() => setConsoleVisible(v => !v)}
            height={consoleHeight}
            onResizeStart={startConsoleResize}
          />
          <StatusBar
            connected={connected}
            accountId={accountId}
            region={region}
            profile={profile}
            syncing={syncing}
            lastSynced={lastSynced}
            syncProgress={syncProgress}
            onSyncNow={handleSyncNow}
          />
        </div>
      </div>
    </div>
  );
}
