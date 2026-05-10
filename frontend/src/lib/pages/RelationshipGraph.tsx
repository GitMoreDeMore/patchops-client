import { useState, useEffect, useRef } from "react";
import { invoke } from "../wails";
import type { TabId, GraphData, GraphNode, GraphEdge } from "../types";
import InfoSheet from "../components/InfoSheet";

interface SearchResult {
  category: string; id: string; title: string; subtitle: string;
  nav_tab: string; nav_context: string | null;
}

function RgResultIcon({ category }: { category: string }) {
  return (
    <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      {category === "instance" && <><rect x="2" y="2" width="20" height="8" rx="2"/><rect x="2" y="14" width="20" height="8" rx="2"/><circle cx="6" cy="6" r="1"/><circle cx="6" cy="18" r="1"/></>}
      {category === "maintenance_window" && <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>}
      {category === "baseline" && <><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><rect x="8" y="2" width="8" height="4" rx="1"/></>}
      {category === "resource_group" && <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>}
      {category === "execution" && <><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></>}
      {!["instance","maintenance_window","baseline","resource_group","execution"].includes(category) && <><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></>}
    </svg>
  );
}

// ── Layout constants ──────────────────────────────────────────────────────────

const CARD_W = 172;
const CARD_H = 58;
const CARD_GAP = 9;
const COL_SIDE_PAD = 12;
const COL_W = CARD_W + COL_SIDE_PAD * 2;   // 196
const COL_GAP = 52;
const COL_HEADER_H = 36;
const COL_HEADER_GAP = 8;
const GROUP_SECTION_GAP = 14; // vertical gap between stacked groups in one slot
const MAP_TOP = 16;
const MAP_SIDE = 20;

// Slots: a slot is one column position; multiple types can share a slot (stacked vertically).
// Task + Execution share the first slot so they stay adjacent to Maint. Windows
// without their column forcing other types to route through.
const COL_SLOTS: { types: string[]; topOffset: number }[] = [
  { types: ["task", "execution"],  topOffset: 32 },
  { types: ["maintenance_window"], topOffset: 0  },
  { types: ["resource_group"],     topOffset: 32 },
  { types: ["instance"],           topOffset: 0  },
  { types: ["baseline"],           topOffset: 32 },
];

const MAX_VISIBLE = 10;

const NODE_COLORS: Record<string, string> = {
  instance: "#3b82f6", baseline: "#8b5cf6", resource_group: "#10b981",
  maintenance_window: "#f59e0b", execution: "#ef4444", task: "#f97316",
};

const TYPE_DISPLAY: Record<string, string> = {
  instance: "Instances", baseline: "Baselines", resource_group: "Resource Groups",
  maintenance_window: "Maint. Windows", execution: "Executions", task: "Tasks",
};

const NAV_TYPE_MAP: Record<string, { tab: TabId; contextKey?: string }> = {
  instance: { tab: "server-detail", contextKey: "instanceId" },
  baseline: { tab: "baseline-detail", contextKey: "baselineId" },
  resource_group: { tab: "resource-groups" },
  maintenance_window: { tab: "maintenance-windows" },
  execution: { tab: "maintenance-windows" },
  task: { tab: "maintenance-windows" },
};

// ── Layout computation ────────────────────────────────────────────────────────

interface NodePos { x: number; y: number; }
interface GroupDef {
  type: string;
  nodes: GraphNode[];       // all nodes of this type
  visibleNodes: GraphNode[]; // capped to MAX_VISIBLE unless expanded
  hiddenCount: number;
}
interface SlotDef {
  key: string;              // for React key
  x: number;
  topOffset: number;
  groups: GroupDef[];
}

function buildLayout(
  nodes: GraphNode[],
  centerId: string,
  collapsed: Set<string>,
  expanded: Set<string>
): { slots: SlotDef[]; nodePos: Map<string, NodePos>; canvasW: number; canvasH: number } {
  const byType = new Map<string, GraphNode[]>();
  for (const { types } of COL_SLOTS) {
    for (const t of types) {
      const ns = nodes.filter(n => n.node_type === t);
      if (ns.length === 0) continue;
      ns.sort((a, b) => (a.id === centerId ? -1 : b.id === centerId ? 1 : 0));
      byType.set(t, ns);
    }
  }
  const slots: SlotDef[] = [];
  let xCursor = MAP_SIDE;
  for (const { types, topOffset } of COL_SLOTS) {
    const groups: GroupDef[] = [];
    for (const t of types) {
      if (!byType.has(t)) continue;
      const allNodes = byType.get(t)!;
      const visibleNodes = expanded.has(t) ? allNodes : allNodes.slice(0, MAX_VISIBLE);
      groups.push({ type: t, nodes: allNodes, visibleNodes, hiddenCount: allNodes.length - visibleNodes.length });
    }
    if (groups.length === 0) continue;
    slots.push({ key: types.join("+"), x: xCursor, topOffset, groups });
    xCursor += COL_W + COL_GAP;
  }
  const canvasW = Math.max(500, xCursor - COL_GAP + MAP_SIDE);
  const nodePos = new Map<string, NodePos>();
  let maxH = MAP_TOP + COL_HEADER_H + 24;
  for (const slot of slots) {
    let y = slot.topOffset + MAP_TOP + COL_HEADER_H + COL_HEADER_GAP;
    for (let gi = 0; gi < slot.groups.length; gi++) {
      const group = slot.groups[gi];
      if (gi > 0) y += GROUP_SECTION_GAP + COL_HEADER_H + COL_HEADER_GAP;
      if (!collapsed.has(group.type)) {
        for (const n of group.visibleNodes) {
          nodePos.set(n.id, { x: slot.x + COL_SIDE_PAD, y });
          y += CARD_H + CARD_GAP;
        }
        if (group.hiddenCount > 0) y += 28 + CARD_GAP;
      }
    }
    maxH = Math.max(maxH, y + 24);
  }
  return { slots, nodePos, canvasW, canvasH: Math.max(300, maxH) };
}

function makeEdgePath(
  edge: GraphEdge,
  nodePos: Map<string, NodePos>
): { d: string; lx: number; ly: number } | null {
  const sp = nodePos.get(edge.source);
  const tp = nodePos.get(edge.target);
  if (!sp || !tp) return null;
  const sy = sp.y + CARD_H / 2;
  const ty = tp.y + CARD_H / 2;
  if (sp.x === tp.x) {
    // same slot — arc out to the right
    const ox = sp.x + CARD_W + 44;
    return {
      d: `M ${sp.x + CARD_W} ${sy} C ${ox} ${sy} ${ox} ${ty} ${tp.x + CARD_W} ${ty}`,
      lx: ox + 10, ly: (sy + ty) / 2,
    };
  }
  let x1: number, x2: number, dir: number;
  if (sp.x < tp.x) { x1 = sp.x + CARD_W; x2 = tp.x;           dir = 1;  }
  else             { x1 = sp.x;           x2 = tp.x + CARD_W;  dir = -1; }
  const cpDx = Math.abs(x2 - x1) * 0.48;
  return {
    d: `M ${x1} ${sy} C ${x1 + dir * cpDx} ${sy} ${x2 - dir * cpDx} ${ty} ${x2} ${ty}`,
    lx: (x1 + x2) / 2, ly: (sy + ty) / 2 - 7,
  };
}

// ── Component ─────────────────────────────────────────────────────────────────

interface Props { onNavigate: (tab: TabId, context?: any) => void; }

export default function RelationshipGraph({ onNavigate }: Props) {
  const [query, setQuery] = useState("");
  const [searchResults, setSearchResults] = useState<SearchResult[]>([]);
  const [showDropdown, setShowDropdown] = useState(false);
  const searchTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const searchWrapRef = useRef<HTMLDivElement>(null);
  const [graphData, setGraphData] = useState<GraphData | null>(null);
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState("");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [hoveredId, setHoveredId] = useState<string | null>(null);
  const [collapsedCols, setCollapsedCols] = useState<Set<string>>(new Set());
  const [expandedCols, setExpandedCols] = useState<Set<string>>(new Set());

  // Pan/zoom state
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const [zoom, setZoom] = useState(1);
  const [isPanning, setIsPanning] = useState(false);
  const panStart = useRef({ x: 0, y: 0, panX: 0, panY: 0 });
  const canvasWrapRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const h = (e: MouseEvent) => {
      if (searchWrapRef.current && !searchWrapRef.current.contains(e.target as Node))
        setShowDropdown(false);
    };
    document.addEventListener("mousedown", h);
    return () => document.removeEventListener("mousedown", h);
  }, []);

  useEffect(() => {
    if (!query.trim()) { setSearchResults([]); setShowDropdown(false); return; }
    if (searchTimerRef.current) clearTimeout(searchTimerRef.current);
    searchTimerRef.current = setTimeout(async () => {
      try {
        const r = await invoke<SearchResult[]>("global_search", { query });
        setSearchResults(r); setShowDropdown(r.length > 0);
      } catch { setSearchResults([]); }
    }, 200);
    return () => { if (searchTimerRef.current) clearTimeout(searchTimerRef.current); };
  }, [query]);

  async function loadGraph(nType: string, nId: string) {
    setLoading(true); setErrorMsg(""); setSelectedId(null);
    setCollapsedCols(new Set(["task"]));
    setExpandedCols(new Set());
    try {
      const data = await invoke<GraphData>("get_resource_relationships", { nodeType: nType, nodeId: nId });
      setGraphData(data);
      setSelectedId(null);
      // Schedule auto-fit after render
      requestAnimationFrame(() => {
        const layout = buildLayout(data.nodes, data.center_id, new Set(["task"]), new Set());
        fitToView(layout.canvasW, layout.canvasH);
      });
    } catch (e: any) { setErrorMsg(String(e)); }
    setLoading(false);
  }

  function selectResult(r: SearchResult) {
    setQuery(r.title); setShowDropdown(false);
    const M: Record<string, string> = {
      instance: "instance", maintenance_window: "maintenance_window",
      baseline: "baseline", resource_group: "resource_group", execution: "execution",
    };
    loadGraph(M[r.category] ?? r.category, r.id);
  }

  // Auto-fit and center when graph loads or layout changes
  function fitToView(cw: number, ch: number) {
    const wrap = canvasWrapRef.current;
    if (!wrap || cw === 0 || ch === 0) return;
    const wrapW = wrap.clientWidth;
    const wrapH = wrap.clientHeight;
    const padded = 40; // padding around content
    const scaleX = (wrapW - padded) / cw;
    const scaleY = (wrapH - padded) / ch;
    const newZoom = Math.min(Math.max(Math.min(scaleX, scaleY), 0.3), 1.2);
    const newPanX = (wrapW - cw * newZoom) / 2;
    const newPanY = (wrapH - ch * newZoom) / 2;
    setZoom(newZoom);
    setPan({ x: newPanX, y: newPanY });
  }

  // Wheel zoom (centered on cursor)
  function handleWheel(e: React.WheelEvent) {
    e.preventDefault();
    const wrap = canvasWrapRef.current;
    if (!wrap) return;
    const rect = wrap.getBoundingClientRect();
    const mx = e.clientX - rect.left;
    const my = e.clientY - rect.top;
    const factor = e.deltaY < 0 ? 1.12 : 1 / 1.12;
    const newZoom = Math.min(Math.max(zoom * factor, 0.2), 3);
    const scale = newZoom / zoom;
    setPan({ x: mx - (mx - pan.x) * scale, y: my - (my - pan.y) * scale });
    setZoom(newZoom);
  }

  // Pan via mouse drag
  function handlePanStart(e: React.MouseEvent) {
    if (e.button !== 0) return; // left button only
    // Don't start panning if clicking on a card or button
    const target = e.target as HTMLElement;
    if (target.closest(".rg-card, button, .rg-col-header")) return;
    setIsPanning(true);
    panStart.current = { x: e.clientX, y: e.clientY, panX: pan.x, panY: pan.y };
  }

  useEffect(() => {
    if (!isPanning) return;
    function onMove(e: MouseEvent) {
      const dx = e.clientX - panStart.current.x;
      const dy = e.clientY - panStart.current.y;
      setPan({ x: panStart.current.panX + dx, y: panStart.current.panY + dy });
    }
    function onUp() { setIsPanning(false); }
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
    return () => { window.removeEventListener("mousemove", onMove); window.removeEventListener("mouseup", onUp); };
  }, [isPanning]);

  const { slots, nodePos, canvasW, canvasH } = graphData
    ? buildLayout(graphData.nodes, graphData.center_id, collapsedCols, expandedCols)
    : { slots: [], nodePos: new Map<string, NodePos>(), canvasW: 500, canvasH: 300 };

  // Nodes with a direct edge to/from the root — these are always fully visible.
  const rootDirectNeighbors = new Set<string>();
  if (graphData) {
    graphData.edges.forEach(e => {
      if (e.source === graphData.center_id) rootDirectNeighbors.add(e.target);
      if (e.target === graphData.center_id) rootDirectNeighbors.add(e.source);
    });
  }

  // Selected node's edges — persist as highlighted even without hover.
  // Fall back to center_id when nothing is explicitly selected.
  const effectiveSelectedId = selectedId ?? graphData?.center_id ?? null;
  const selectedEdgeIdx = new Set<number>();
  const selectedConnectedTo = new Set<string>();
  if (effectiveSelectedId && graphData) {
    graphData.edges.forEach((e, i) => {
      if (e.source === effectiveSelectedId || e.target === effectiveSelectedId) {
        selectedConnectedTo.add(e.source === effectiveSelectedId ? e.target : e.source);
        selectedEdgeIdx.add(i);
      }
    });
  }

  // On hover: highlight that node's own connections, overriding the root-based dimming.
  const hoverConnectedTo = new Set<string>();
  const hoverEdgeIdx = new Set<number>();
  if (hoveredId && graphData) {
    graphData.edges.forEach((e, i) => {
      if (e.source === hoveredId || e.target === hoveredId) {
        hoverConnectedTo.add(e.source === hoveredId ? e.target : e.source);
        hoverEdgeIdx.add(i);
      }
    });
  }

  // Combined: hovered edges take precedence; selected edges glow dimly if no hover.
  const highlightedEdgeIdx = hoveredId ? hoverEdgeIdx : selectedEdgeIdx;

  const selectedNode = graphData?.nodes.find(n => n.id === selectedId) ?? null;
  const SEARCH_CAT_LABEL: Record<string, string> = {
    instance: "Instance", maintenance_window: "Maint. Window",
    baseline: "Baseline", resource_group: "Resource Group", execution: "Execution",
  };

  return (
    <>
    <div className="rg-page">
      <div className="rg-header">
        <div className="page-title-row">
          <h2>Resource Map</h2>
          <InfoSheet title="Resource Map">
            <h4>What is this page?</h4>
            <p>An interactive graph showing relationships between AWS resources in your patching infrastructure — instances, baselines, resource groups, maintenance windows, and executions.</p>
            <h4>How to use</h4>
            <ul>
              <li>Search for any resource by name or ID to center the graph on it</li>
              <li>Click any node to view its details in the side panel</li>
              <li>Drag to pan, scroll to zoom, click edges to see relationship types</li>
            </ul>
            <h4>Node types</h4>
            <ul>
              <li><strong>Instance</strong> — An SSM-managed EC2 instance</li>
              <li><strong>Baseline</strong> — A Patch Baseline defining compliance rules</li>
              <li><strong>Resource Group</strong> — A tag-based grouping of instances</li>
              <li><strong>Maintenance Window</strong> — A scheduled patching time slot</li>
              <li><strong>Execution</strong> — A past or active window run</li>
            </ul>
            <h4>Tips</h4>
            <p>Use this view to understand how resources connect — e.g., which instances are covered by which baselines and windows, and whether any are orphaned.</p>
          </InfoSheet>
        </div>
      </div>
      <div className="rg-search-wrap" ref={searchWrapRef}>
        <div className="rg-search-bar">
          <svg className="rg-search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
          </svg>
          <input className="rg-search-input"
            placeholder="Search for any resource to map its relationships…"
            value={query} onChange={e => setQuery(e.target.value)}
            onFocus={() => searchResults.length > 0 && setShowDropdown(true)}
            autoComplete="off" spellCheck={false}
          />
          {query && (
            <button className="rg-search-clear" onClick={() => { setQuery(""); setSearchResults([]); setShowDropdown(false); }}>x</button>
          )}
        </div>
        {showDropdown && searchResults.length > 0 && (
          <div className="rg-dropdown">
            {searchResults.map(r => {
              const color = NODE_COLORS[r.category] ?? "#64748b";
              return (
                <button key={`${r.category}:${r.id}`} className="rg-dropdown-item"
                  onMouseDown={e => { e.preventDefault(); selectResult(r); }}>
                  <span className="rg-dropdown-icon" style={{ color }}>
                    <RgResultIcon category={r.category} />
                  </span>
                  <span className="rg-dropdown-content">
                    <span className="rg-dropdown-title">{r.title}</span>
                    <span className="rg-dropdown-sub">{r.subtitle}</span>
                  </span>
                  <span className="rg-dropdown-type" style={{ color, borderColor: color }}>
                    {SEARCH_CAT_LABEL[r.category] ?? r.category}
                  </span>
                </button>
              );
            })}
          </div>
        )}
      </div>

      <div className="rg-body">
        <div className="rg-canvas-wrap" ref={canvasWrapRef}>
          {loading && <div className="rg-overlay"><div className="rg-spinner"/><span>Loading relationships...</span></div>}
          {errorMsg && <div className="rg-overlay"><span className="rg-error">{errorMsg}</span></div>}
          {!loading && !graphData && !errorMsg && (
            <div className="rg-empty">
              <svg viewBox="0 0 80 52" fill="none" className="rg-empty-icon" style={{ width: 100, height: 64 }}>
                <rect x="2"  y="8" width="20" height="36" rx="3" stroke="currentColor" strokeWidth="1.5" opacity="0.4"/>
                <rect x="30" y="8" width="20" height="36" rx="3" stroke="currentColor" strokeWidth="1.5" opacity="0.4"/>
                <rect x="58" y="8" width="20" height="36" rx="3" stroke="currentColor" strokeWidth="1.5" opacity="0.4"/>
                <rect x="5"  y="18" width="14" height="7" rx="2" stroke="currentColor" strokeWidth="1" opacity="0.4"/>
                <rect x="5"  y="30" width="14" height="7" rx="2" stroke="currentColor" strokeWidth="1" opacity="0.25"/>
                <rect x="33" y="18" width="14" height="7" rx="2" stroke="currentColor" strokeWidth="1" opacity="0.4"/>
                <rect x="61" y="18" width="14" height="7" rx="2" stroke="currentColor" strokeWidth="1" opacity="0.4"/>
                <path d="M 19 21.5 C 25 21.5 25 21.5 30 21.5" stroke="currentColor" strokeWidth="1" opacity="0.35"/>
                <path d="M 47 21.5 C 53 21.5 53 21.5 58 21.5" stroke="currentColor" strokeWidth="1" opacity="0.35"/>
                <path d="M 19 33.5 C 25 33.5 25 21.5 30 21.5" stroke="currentColor" strokeWidth="1" opacity="0.2"/>
              </svg>
              <p className="rg-empty-title">Resource Map</p>
              <p className="rg-empty-sub">Search for any instance, resource group, baseline, maintenance window,<br/>or execution to see all of its relationships in a structured map.</p>
            </div>
          )}

          {graphData && (
            <div className="rg-map-scroll"
              onWheel={handleWheel}
              onMouseDown={handlePanStart}
              style={{ cursor: isPanning ? "grabbing" : "grab" }}
            >
              <div className="rg-map-inner" style={{
                width: canvasW, minHeight: canvasH,
                transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom})`,
                transformOrigin: "0 0",
              }}>

                <svg className="rg-edge-svg" width={canvasW} height={canvasH}>
                  <defs>
                    <marker id="rg-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="5" markerHeight="5" orient="auto">
                      <path d="M 0 0 L 10 5 L 0 10 z" fill="var(--text-secondary)" opacity="0.5"/>
                    </marker>
                    <marker id="rg-arr-hi" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="5" markerHeight="5" orient="auto">
                      <path d="M 0 0 L 10 5 L 0 10 z" fill="var(--accent)"/>
                    </marker>
                  </defs>
                  {graphData.edges.map((edge, i) => {
                    const ep = makeEdgePath(edge, nodePos);
                    if (!ep) return null;
                    const isHoverHi = hoverEdgeIdx.has(i);
                    const isSelHi   = selectedEdgeIdx.has(i);
                    const isHi = isHoverHi || (!hoveredId && isSelHi);
                    const touchesRoot = edge.source === graphData.center_id || edge.target === graphData.center_id
                      || rootDirectNeighbors.has(edge.source) && edge.target === graphData.center_id
                      || rootDirectNeighbors.has(edge.target) && edge.source === graphData.center_id;
                    const isIndirectEdge = !touchesRoot
                      && !rootDirectNeighbors.has(edge.source)
                      && !rootDirectNeighbors.has(edge.target);
                    let edgeOpacity: number;
                    if (isHi)                                  edgeOpacity = 1;
                    else if (hoveredId)                        edgeOpacity = isSelHi ? 0.35 : 0.07;
                    else if (selectedId && isSelHi)            edgeOpacity = 0.85;
                    else if (isIndirectEdge)                   edgeOpacity = 0.18;
                    else                                       edgeOpacity = 0.5;
                    const pathId = `edge-path-${i}`;
                    return (
                      <g key={i}>
                        <path id={pathId} d={ep.d} fill="none"
                          stroke={isHi ? "var(--accent)" : isSelHi ? "var(--accent)" : "var(--border)"}
                          strokeWidth={isHi ? 2 : isSelHi ? 1.5 : 1.5}
                          opacity={edgeOpacity}
                          markerEnd={`url(#${isHi || isSelHi ? "rg-arr-hi" : "rg-arr"})`}
                        />
                        {isHi && (
                          <text fontSize={9} fill="var(--accent)" opacity={0.85}
                            style={{ fontFamily: "system-ui, sans-serif", pointerEvents: "none" }}>
                            <textPath href={`#${pathId}`} startOffset="50%" textAnchor="middle">
                              <tspan dy="-6">{edge.label}</tspan>
                            </textPath>
                          </text>
                        )}
                      </g>
                    );
                  })}
                </svg>

                {slots.map(slot => (
                  <div key={slot.key} className="rg-col"
                    style={{ left: slot.x, top: slot.topOffset + MAP_TOP, width: COL_W } as React.CSSProperties}>
                    {slot.groups.map((group, gi) => {
                      const color = NODE_COLORS[group.type] ?? "#64748b";
                      const isCollapsed = collapsedCols.has(group.type);
                      return (
                        <div key={group.type} className={gi > 0 ? "rg-col-group-section" : undefined}>
                          <button
                            className={`rg-col-header${isCollapsed ? " collapsed" : ""}`}
                            onClick={() => setCollapsedCols(prev => {
                              const n = new Set(prev);
                              n.has(group.type) ? n.delete(group.type) : n.add(group.type);
                              return n;
                            })}
                            style={{ "--col-color": color } as React.CSSProperties}
                          >
                            <span className="rg-col-dot" style={{ background: color }}/>
                            <span className="rg-col-title">{TYPE_DISPLAY[group.type] ?? group.type}</span>
                            <span className="rg-col-count">{group.nodes.length}</span>
                            <svg className={`rg-col-chevron${isCollapsed ? "" : " open"}`}
                              width="12" height="12" viewBox="0 0 24 24" fill="none"
                              stroke="currentColor" strokeWidth="2.5">
                              <polyline points="6 9 12 15 18 9"/>
                            </svg>
                          </button>
                          {!isCollapsed && (
                            <div className="rg-col-cards">
                              {group.visibleNodes.map(n => {
                                const isCenter   = n.id === graphData.center_id;
                                const isSelected = n.id === selectedId;
                                const isHovered  = n.id === hoveredId;
                                const isIndirect = !isCenter && !rootDirectNeighbors.has(n.id);
                                const isHoverDimmed = !!hoveredId && !isHovered && !hoverConnectedTo.has(n.id) && n.id !== graphData.center_id
                                  && n.id !== selectedId;
                                return (
                                  <div key={n.id}
                                    className={[
                                      "rg-card",
                                      isCenter    ? "rg-card--center"    : "",
                                      isSelected  ? "rg-card--selected"  : "",
                                      isHoverDimmed ? "rg-card--dimmed rg-card--hover-dim" :
                                        (!hoveredId && isIndirect) ? "rg-card--dimmed" : "",
                                    ].filter(Boolean).join(" ")}
                                    style={{ "--node-color": color } as React.CSSProperties}
                                    onClick={() => setSelectedId(prev => prev === n.id ? null : n.id)}
                                    onMouseEnter={() => setHoveredId(n.id)}
                                    onMouseLeave={() => setHoveredId(null)}
                                  >
                                    <div className="rg-card-accent" style={{ background: color }}/>
                                    <div className="rg-card-body">
                                      <div className="rg-card-label">{n.label}</div>
                                      {n.subtitle && <div className="rg-card-sub">{n.subtitle}</div>}
                                    </div>
                                    {isCenter && (
                                      <span className="rg-card-root-pip" title="Search root" style={{ color: color }}>
                                        <svg viewBox="0 0 16 16" width="11" height="11" fill="currentColor">
                                          <path d="M8 0a4 4 0 0 1 4 4c0 2.5-4 9-4 9S4 6.5 4 4a4 4 0 0 1 4-4zm0 2.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3z"/>
                                        </svg>
                                      </span>
                                    )}
                                  </div>
                                );
                              })}
                              {group.hiddenCount > 0 && (
                                <button className="rg-col-expand-btn"
                                  style={{ "--col-color": color } as React.CSSProperties}
                                  onClick={() => setExpandedCols(prev => {
                                    const n = new Set(prev); n.add(group.type); return n;
                                  })}>
                                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
                                    <polyline points="6 9 12 15 18 9"/>
                                  </svg>
                                  {group.hiddenCount} more
                                </button>
                              )}
                              {group.hiddenCount === 0 && expandedCols.has(group.type) && (
                                <button className="rg-col-expand-btn rg-col-expand-btn--collapse"
                                  style={{ "--col-color": color } as React.CSSProperties}
                                  onClick={() => setExpandedCols(prev => {
                                    const n = new Set(prev); n.delete(group.type); return n;
                                  })}>
                                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
                                    <polyline points="18 15 12 9 6 15"/>
                                  </svg>
                                  Collapse
                                </button>
                              )}
                            </div>
                          )}
                        </div>
                      );
                    })}
                  </div>
                ))}
              </div>
            </div>
          )}

          {graphData && (
            <div className="rg-stats">
              <button className="rg-fit-btn" onClick={() => fitToView(canvasW, canvasH)} title="Fit to view">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7"/>
                </svg>
              </button>
              <span>{Math.round(zoom * 100)}%</span>
              <span>·</span>
              <span>{graphData.nodes.length} nodes · {graphData.edges.length} edges</span>
            </div>
          )}
        </div>

      </div>
    </div>

    {/* ── Drawer (right slide-over) ── */}
    <div className={`drawer-panel${selectedNode ? " drawer-open" : ""}`}>
      <div className="drawer-header">
        <div className="drawer-title-area">
          <span className="drawer-title">{selectedNode?.label ?? ""}</span>
          {selectedNode && (
            <span className="drawer-subtitle" style={{ color: NODE_COLORS[selectedNode.node_type] ?? "#64748b" }}>
              {(TYPE_DISPLAY[selectedNode.node_type] ?? selectedNode.node_type).replace(/s$/, "")}
            </span>
          )}
        </div>
        <button className="drawer-close" onClick={() => setSelectedId(null)}>
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="2.5">
            <line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>
          </svg>
        </button>
      </div>
      {selectedNode && (
        <div className="drawer-body">
          {selectedNode.subtitle && (
            <p style={{ margin: 0, fontSize: 12, color: "var(--text-secondary)" }}>{selectedNode.subtitle}</p>
          )}
          {Object.keys(selectedNode.meta).length > 0 && (
            <div>
              <div className="drawer-output-label" style={{ marginBottom: 6 }}>Properties</div>
              <div className="drawer-meta-grid">
                {Object.entries(selectedNode.meta).map(([k, v]) => (
                  <>
                    <span key={k+"k"} className="drawer-meta-key">{k.replace(/_/g, " ")}</span>
                    <span key={k+"v"} className="drawer-meta-val">{v}</span>
                  </>
                ))}
              </div>
            </div>
          )}
          <div style={{ display: "flex", flexDirection: "column", gap: 8, marginTop: 4 }}>
            <button className="rg-detail-btn rg-detail-btn--primary"
              onClick={() => {
                const idx = selectedNode.id.indexOf(":");
                loadGraph(selectedNode.id.slice(0, idx), selectedNode.id.slice(idx + 1));
              }}>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <circle cx="12" cy="12" r="3"/>
                <path d="M12 2v2m0 16v2M2 12h2m16 0h2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/>
              </svg>
              Expand as Root
            </button>
            {NAV_TYPE_MAP[selectedNode.node_type] && (
              <button className="rg-detail-btn"
                onClick={() => {
                  const idx = selectedNode.id.indexOf(":");
                  const mapping = NAV_TYPE_MAP[selectedNode.node_type];
                  if (!mapping) return;
                  const ctx: any = {};
                  if (mapping.contextKey) ctx[mapping.contextKey] = selectedNode.id.slice(idx + 1);
                  onNavigate(mapping.tab, ctx);
                }}>
                Open Details
              </button>
            )}
          </div>
        </div>
      )}
    </div>
    </>
  );
}
