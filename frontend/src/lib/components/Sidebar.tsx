import { useState, useRef, useCallback } from "react";
import type { TabId } from "../types";

interface Props {
  activeTab: TabId;
  onNavigate: (tab: TabId) => void;
  demoMode?: boolean;
  headerless?: boolean;
  collapsed?: boolean;
  onToggleCollapse?: () => void;
  attentionCount?: number;
}

interface NavItem { id: TabId; label: string; icon: string }

const DEFAULT_NAV: NavItem[] = [
  { id: "dashboard", label: "Fleet", icon: "dashboard" },
  { id: "compliance", label: "Compliance", icon: "shield" },
  { id: "patch-preview", label: "Patch Preview", icon: "eye" },
  { id: "maintenance-windows", label: "Maint. Windows", icon: "wrench" },
  { id: "calendar", label: "Calendar", icon: "calendar" },
  { id: "baselines", label: "Baselines", icon: "clipboard" },
  { id: "documents", label: "Documents", icon: "file-text" },
  { id: "resource-groups", label: "Res. Groups", icon: "folder" },
  { id: "relationship-graph", label: "Resource Map", icon: "graph" },
  { id: "settings", label: "Settings", icon: "gear" },
];

const NAV_BY_ID = new Map(DEFAULT_NAV.map(n => [n.id, n]));
const STORAGE_KEY = "patchops:sidebar-order";

function loadOrder(): NavItem[] {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (!saved) return DEFAULT_NAV;
    const ids: TabId[] = JSON.parse(saved);
    // Rebuild from saved order, adding any new items not in saved list
    const ordered: NavItem[] = [];
    const seen = new Set<TabId>();
    for (const id of ids) {
      const item = NAV_BY_ID.get(id);
      if (item) { ordered.push(item); seen.add(id); }
    }
    for (const item of DEFAULT_NAV) {
      if (!seen.has(item.id)) ordered.push(item);
    }
    return ordered;
  } catch {
    return DEFAULT_NAV;
  }
}

function saveOrder(items: NavItem[]) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(items.map(i => i.id)));
}

function NavIcon({ icon }: { icon: string }) {
  return (
    <svg className="nav-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      {icon === "dashboard" && <><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></>}
      {icon === "shield" && <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>}
      {icon === "wrench" && <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>}
      {icon === "clipboard" && <><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><rect x="8" y="2" width="8" height="4" rx="1"/></>}
      {icon === "folder" && <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>}
      {icon === "clock" && <><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></>}
      {icon === "bolt" && <polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>}
      {icon === "calendar" && <><rect x="3" y="4" width="18" height="18" rx="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></>}
      {icon === "gear" && <><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></>
      }
      {icon === "file-text" && <><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/></>}
      {icon === "eye" && <><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></>}
      {icon === "graph" && (
        <>
          <circle cx="5" cy="12" r="2"/>
          <circle cx="19" cy="5" r="2"/>
          <circle cx="19" cy="19" r="2"/>
          <circle cx="12" cy="8" r="2"/>
          <line x1="7" y1="11" x2="10" y2="9"/>
          <line x1="7" y1="13" x2="17" y2="18"/>
          <line x1="14" y1="8" x2="17" y2="6"/>
          <line x1="17" y1="8" x2="17" y2="17"/>
        </>
      )}
    </svg>
  );
}

export default function Sidebar({ activeTab, onNavigate, demoMode = false, headerless = false, collapsed = false, onToggleCollapse, attentionCount = 0 }: Props) {
  const [items, setItems] = useState<NavItem[]>(loadOrder);
  const dragIdx = useRef<number | null>(null);
  const [dragOver, setDragOver] = useState<number | null>(null);

  const onDragStart = useCallback((e: React.DragEvent, idx: number) => {
    dragIdx.current = idx;
    e.dataTransfer.effectAllowed = "move";
    // Make the drag image semi-transparent
    const el = e.currentTarget as HTMLElement;
    el.style.opacity = "0.5";
  }, []);

  const onDragEnd = useCallback((e: React.DragEvent) => {
    (e.currentTarget as HTMLElement).style.opacity = "";
    dragIdx.current = null;
    setDragOver(null);
  }, []);

  const onDragOver = useCallback((e: React.DragEvent, idx: number) => {
    e.preventDefault();
    e.dataTransfer.dropEffect = "move";
    setDragOver(idx);
  }, []);

  const onDrop = useCallback((e: React.DragEvent, dropIdx: number) => {
    e.preventDefault();
    const fromIdx = dragIdx.current;
    if (fromIdx === null || fromIdx === dropIdx) { setDragOver(null); return; }
    setItems(prev => {
      const next = [...prev];
      const [moved] = next.splice(fromIdx, 1);
      next.splice(dropIdx, 0, moved);
      saveOrder(next);
      return next;
    });
    setDragOver(null);
  }, []);

  return (
    <nav className={`sidebar${headerless ? " headerless" : ""}${collapsed ? " collapsed" : ""}`}>
      {!headerless && (
        <div className="brand">
          <svg className="brand-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>
            <path d="M9 12l2 2 4-4"/>
          </svg>
          {!collapsed && <span className="brand-name">PatchOps</span>}
        </div>
      )}
      {demoMode && !collapsed && (
        <div className="demo-banner">DEMO MODE</div>
      )}
      <ul className="nav-list">
        {items.map((item, idx) => (
          <li
            key={item.id}
            draggable
            onDragStart={e => onDragStart(e, idx)}
            onDragEnd={onDragEnd}
            onDragOver={e => onDragOver(e, idx)}
            onDrop={e => onDrop(e, idx)}
            className={dragOver === idx ? "nav-drop-target" : ""}
          >
            <button
              className={`nav-item${activeTab === item.id ? " active" : ""}`}
              onClick={() => onNavigate(item.id)}
              title={item.label}
            >
              <NavIcon icon={item.icon} />
              <span className="nav-label">{item.label}</span>
              {item.id === "dashboard" && attentionCount > 0 && (
                <span className="nav-badge">{attentionCount > 9 ? "9+" : attentionCount}</span>
              )}
            </button>
          </li>
        ))}
      </ul>
      {!collapsed && <div className="version">v0.1.0</div>}
      {onToggleCollapse && (
        <button
          className="collapse-toggle"
          onClick={onToggleCollapse}
          title={collapsed ? "Expand sidebar" : "Collapse sidebar"}
        >
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
            {collapsed
              ? <polyline points="9 18 15 12 9 6"/>
              : <polyline points="15 18 9 12 15 6"/>
            }
          </svg>
        </button>
      )}
    </nav>
  );
}
