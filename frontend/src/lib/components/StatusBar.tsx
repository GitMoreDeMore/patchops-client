import { useState, useEffect } from "react";

interface Props {
  connected?: boolean;
  accountId?: string;
  region?: string;
  profile?: string;
  syncing?: boolean;
  lastSynced?: string;
  syncProgress?: string;
  onSyncNow?: () => void;
}

function formatRelativeTime(iso: string): string {
  try {
    const diffSec = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
    if (diffSec < 60) return "just now";
    const diffMin = Math.floor(diffSec / 60);
    if (diffMin < 60) return `${diffMin}m ago`;
    return `${Math.floor(diffMin / 60)}h ago`;
  } catch (_) {
    return "";
  }
}

export default function StatusBar({
  connected = false,
  accountId = "",
  region = "",
  profile = "",
  syncing = false,
  lastSynced = "",
  syncProgress = "",
  onSyncNow,
}: Props) {
  const [lastSyncedDisplay, setLastSyncedDisplay] = useState("");

  useEffect(() => {
    if (!lastSynced) { setLastSyncedDisplay(""); return; }
    setLastSyncedDisplay(formatRelativeTime(lastSynced));
    const timer = setInterval(() => {
      setLastSyncedDisplay(formatRelativeTime(lastSynced));
    }, 30000); // update every 30s
    return () => clearInterval(timer);
  }, [lastSynced]);

  return (
    <footer className="status-bar">
      <div className="status-left">
        <span className={`status-dot${connected ? " connected" : ""}`} />
        <span className="status-text">{connected ? "Connected" : "Not connected"}</span>
        {connected && !syncing && lastSyncedDisplay && (
          <span className="sync-info">Last bulk sync {lastSyncedDisplay}</span>
        )}
        {syncing && (
          <span className="sync-active">
            <svg className="spin-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M21 12a9 9 0 1 1-6.219-8.56"/>
            </svg>
            {syncProgress || "Syncing..."}
          </span>
        )}
      </div>
      <div className="status-right">
        {connected ? (
          <>
            {onSyncNow && (
              <button className="sync-btn" onClick={onSyncNow} disabled={syncing} title="Sync now">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M21 12a9 9 0 1 1-6.219-8.56"/>
                </svg>
              </button>
            )}
            <span className="status-tag">{profile || "default"}</span>
            <span className="status-tag">{region}</span>
            <span className="status-tag">{accountId}</span>
          </>
        ) : (
          <span className="status-hint">Configure AWS credentials in Settings</span>
        )}
      </div>
    </footer>
  );
}
