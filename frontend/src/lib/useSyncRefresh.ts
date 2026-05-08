import { useState, useEffect, useRef, useCallback } from "react";
import { invoke, listen } from "./wails";

export function formatRelativeTime(iso: string): string {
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

/**
 * Listens for backend sync-complete events and provides a targeted refresh.
 *
 * @param categories  Data categories this page cares about.
 *   Valid values: "instances", "compliance", "patches", "baselines",
 *   "windows", "executions", "resource_groups".
 *
 * Returns:
 *   - syncGen: counter that increments when relevant data changes (add to useEffect deps)
 *   - refresh(): triggers a targeted AWS sync for just these categories
 *   - refreshing: true while a targeted refresh is in progress
 *   - lastUpdated: human-readable relative time since this page's data was last refreshed
 */
export function useSyncRefresh(categories: string[]): {
  syncGen: number;
  refresh: () => void;
  refreshing: boolean;
  lastUpdated: string;
} {
  const [gen, setGen] = useState(0);
  const [refreshing, setRefreshing] = useState(false);
  const [updatedAt, setUpdatedAt] = useState("");
  const [lastUpdated, setLastUpdated] = useState("");
  const catsRef = useRef(categories);
  catsRef.current = categories;

  useEffect(() => {
    let unlisten: (() => void) | null = null;
    listen<{ state?: string; synced?: string[]; sync_type?: string; last_synced?: string }>("sync-status", (data) => {
      if (data?.state !== "done") return;
      const cats = catsRef.current;
      if (!data.synced || cats.some((c) => data.synced!.includes(c))) {
        setGen((g) => g + 1);
        setRefreshing(false);
        if (data.last_synced) setUpdatedAt(data.last_synced);
      }
    }).then((fn) => {
      unlisten = fn;
    });
    return () => {
      unlisten?.();
    };
  }, []);

  // Tick the relative time display every 30s
  useEffect(() => {
    if (!updatedAt) { setLastUpdated(""); return; }
    setLastUpdated(formatRelativeTime(updatedAt));
    const timer = setInterval(() => {
      setLastUpdated(formatRelativeTime(updatedAt));
    }, 30000);
    return () => clearInterval(timer);
  }, [updatedAt]);

  // Seed initial value from last bulk sync timestamp
  useEffect(() => {
    invoke<string | null>("GetLastSynced").then((ts) => {
      if (ts && !updatedAt) setUpdatedAt(ts);
    }).catch(() => {});
  }, []);

  const refresh = useCallback(() => {
    setRefreshing(true);
    invoke("SyncCategories", { categories: catsRef.current }).catch(() => {
      setRefreshing(false);
    });
  }, []);

  return { syncGen: gen, refresh, refreshing, lastUpdated };
}
