import { useState, useEffect, useRef, useMemo } from "react";
import { invoke } from "../wails";
import type { CalendarEntry } from "../types";
import { useSyncRefresh } from "../useSyncRefresh";
import DrawerPanel from "../components/DrawerPanel";
import StatusIndicator from "../components/StatusIndicator";
import InfoSheet from "../components/InfoSheet";

interface Props {
  onNavigateToExecution?: (windowId: string) => void;
  onNavigateToWindow?: (windowId: string, windowName?: string) => void;
}

const DAY_HEADERS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const MONTH_NAMES = [
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
];

function statusColor(status: string): string {
  if (status === "SUCCESS") return "var(--badge-green)";
  if (status === "FAILED" || status === "TIMED_OUT") return "var(--badge-red)";
  if (status === "IN_PROGRESS" || status === "RUNNING") return "var(--badge-amber)";
  if (status === "SCHEDULED") return "var(--accent)";
  return "var(--text-secondary)";
}

function daysInMonth(year: number, month: number): number {
  return new Date(year, month, 0).getDate(); // month 1-indexed: new Date(y, m, 0) = last day of month m
}

function firstWeekday(year: number, month: number): number {
  return new Date(year, month - 1, 1).getDay(); // 0=Sun
}

function fmtTime(iso: string): string {
  const t = iso.slice(11, 16);
  return t || "—";
}

export default function PatchingCalendar({ onNavigateToExecution, onNavigateToWindow }: Props) {
  const { syncGen, refresh, refreshing, lastUpdated } = useSyncRefresh(["windows", "executions"]);
  const today = new Date();
  const [year, setYear] = useState(today.getFullYear());
  const [month, setMonth] = useState(today.getMonth() + 1);
  const [entries, setEntries] = useState<CalendarEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [drawerEntry, setDrawerEntry] = useState<CalendarEntry | null>(null);
  const [dayEntries, setDayEntries] = useState<{ date: string; items: CalendarEntry[] } | null>(null);
  const [chipMode, setChipMode] = useState<"full" | "truncated" | "dots">("full");
  const [opFilter, setOpFilter] = useState<string>("all");
  const gridRef = useRef<HTMLDivElement>(null);

  const filteredEntries = useMemo(() => {
    if (opFilter === "all") return entries;
    return entries.filter(e => (e.patch_operation || "") === opFilter);
  }, [entries, opFilter]);

  const installCount = useMemo(() => entries.filter(e => e.patch_operation === "Install").length, [entries]);
  const scanCount = useMemo(() => entries.filter(e => e.patch_operation === "Scan").length, [entries]);
  const otherCount = useMemo(() => entries.filter(e => !e.patch_operation).length, [entries]);

  useEffect(() => {
    const el = gridRef.current;
    if (!el) return;
    const measure = (w: number) => {
      const colW = w / 7;
      if (colW < 68) setChipMode("dots");        // < ~475px grid  → dots
      else if (colW < 105) setChipMode("truncated"); // < ~735px grid  → truncated (…)
      else setChipMode("full");                      // ≥ ~735px grid → full name
    };
    measure(el.getBoundingClientRect().width);
    const ro = new ResizeObserver(([entry]) => measure(entry.contentRect.width));
    ro.observe(el);
    return () => ro.disconnect();
  }, [loading]);

  useEffect(() => { loadEntries(); }, [year, month, syncGen]);

  async function loadEntries() {
    setLoading(true);
    try {
      const result = await invoke<CalendarEntry[]>("get_calendar_entries", { year, month });
      setEntries(result);
    } catch {
      setEntries([]);
    } finally {
      setLoading(false);
    }
  }

  function prevMonth() {
    if (month === 1) { setYear(y => y - 1); setMonth(12); }
    else setMonth(m => m - 1);
  }

  function nextMonth() {
    if (month === 12) { setYear(y => y + 1); setMonth(1); }
    else setMonth(m => m + 1);
  }

  function goToToday() {
    setYear(today.getFullYear());
    setMonth(today.getMonth() + 1);
  }

  // Build grid
  const numDays = daysInMonth(year, month);
  const startOffset = firstWeekday(year, month);
  const todayStr = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, "0")}-${String(today.getDate()).padStart(2, "0")}`;

  // Index entries by date
  const byDate: Record<string, CalendarEntry[]> = {};
  for (const e of filteredEntries) {
    const d = e.start_time.slice(0, 10);
    if (!byDate[d]) byDate[d] = [];
    byDate[d].push(e);
  }

  // Cells: always 42 = 6 rows × 7 cols so grid height never jumps
  const cells: (number | null)[] = [];
  for (let i = 0; i < startOffset; i++) cells.push(null);
  for (let d = 1; d <= numDays; d++) cells.push(d);
  while (cells.length < 42) cells.push(null);

  const MAX_CHIPS = 3;

  // Drawer state helpers
  const isEntryDrawer = !!drawerEntry && !dayEntries;
  const isDayDrawer = !!dayEntries;

  const entryStatusBadge = drawerEntry ? <StatusIndicator status={drawerEntry.status} /> : undefined;

  return (
    <div className="page">
      <div className="cal-page">
        <div className="page-title-row" style={{ marginBottom: 12 }}>
          <h2 className="cal-title">Patching Calendar</h2>
          <InfoSheet title="Patching Calendar">
            <h4>What is this page?</h4>
            <p>A monthly calendar view of all maintenance window executions — past, present, and scheduled. Helps you visualize patching cadence and spot gaps.</p>
            <h4>How to read it</h4>
            <ul>
              <li>Colored dots on each day represent maintenance window executions</li>
              <li><strong>Green</strong> — Successful execution</li>
              <li><strong>Red</strong> — Failed execution</li>
              <li><strong>Amber</strong> — In progress or scheduled</li>
            </ul>
            <h4>Interactions</h4>
            <ul>
              <li>Click a day to see all executions for that date in the detail panel</li>
              <li>From the panel, navigate to the window detail or execution history</li>
            </ul>
            <h4>AWS Resources</h4>
            <p>Aggregates execution data from <code>DescribeMaintenanceWindowExecutions</code> across all windows for the selected month.</p>
          </InfoSheet>
          <div className="page-sync-status">
            {lastUpdated && <span className="sync-age">Updated {lastUpdated}</span>}
            <button className={`page-refresh-btn${refreshing ? " spinning" : ""}`} onClick={refresh} disabled={refreshing} title="Refresh from AWS">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 2v6h-6"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M3 22v-6h6"/><path d="M21 12a9 9 0 0 1-15 6.7L3 16"/></svg>
            </button>
          </div>
        </div>
        <div className="cal-header">
          <div className="filter-bar">
            <button className={`filter-btn${opFilter === "all" ? " active" : ""}`} onClick={() => setOpFilter("all")}>
              All ({entries.length})
            </button>
            {installCount > 0 && (
              <button className={`filter-btn${opFilter === "Install" ? " active" : ""}`} onClick={() => setOpFilter("Install")}>
                Install ({installCount})
              </button>
            )}
            {scanCount > 0 && (
              <button className={`filter-btn${opFilter === "Scan" ? " active" : ""}`} onClick={() => setOpFilter("Scan")}>
                Scan ({scanCount})
              </button>
            )}
            {otherCount > 0 && (
              <button className={`filter-btn${opFilter === "" ? " active" : ""}`} onClick={() => setOpFilter("")}>
                Other ({otherCount})
              </button>
            )}
          </div>
          <div className="cal-nav">
            <button className="btn-icon" onClick={prevMonth} title="Previous month">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="15 18 9 12 15 6"/>
              </svg>
            </button>
            <span className="cal-month-label">{MONTH_NAMES[month - 1]} {year}</span>
            <button className="btn-icon" onClick={nextMonth} title="Next month">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="9 18 15 12 9 6"/>
              </svg>
            </button>
          </div>
          <div className="cal-header-right">
            <button className="btn-secondary" style={{ padding: "4px 10px", fontSize: 12 }} onClick={goToToday}>
              Today
            </button>
          </div>
        </div>

        {loading && entries.length === 0 ? (
          <div className="placeholder"><div className="spinner" /><p>Loading calendar...</p></div>
        ) : (
          <>
            <div className="cal-grid-wrap">
              <div className="cal-grid" ref={gridRef}>
                {DAY_HEADERS.map(d => (
                  <div key={d} className="cal-day-header">{d}</div>
                ))}
                {cells.map((day, i) => {
                  if (!day) return <div key={`pad-${i}`} className="cal-cell cal-cell-empty" />;

                  const dateStr = `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
                  const dayEs = byDate[dateStr] ?? [];
                  const isToday = dateStr === todayStr;
                  const visible = dayEs.slice(0, MAX_CHIPS);
                  const overflow = dayEs.length - MAX_CHIPS;

                  return (
                    <div key={day} className={`cal-cell${isToday ? " cal-today" : ""}`}>
                      <span className="cal-day-num">{day}</span>
                      {chipMode === "dots" ? (
                        <div
                          className="cal-dots"
                          onClick={() => {
                            if (dayEs.length === 0) return;
                            if (dayEs.length === 1) { setDayEntries(null); setDrawerEntry(dayEs[0]); }
                            else { setDrawerEntry(null); setDayEntries({ date: dateStr, items: dayEs }); }
                          }}
                          title={dayEs.length > 0 ? `${dayEs.length} run${dayEs.length !== 1 ? "s" : ""}` : undefined}
                        >
                          {dayEs.slice(0, 8).map(e => (
                            <span
                              key={e.id}
                              className="cal-dot-only"
                              style={{ background: statusColor(e.status) }}
                            />
                          ))}
                        </div>
                      ) : (
                        <div className="cal-chips">
                          {visible.map(e => (
                            <button
                              key={e.id}
                              className={`cal-chip${chipMode === "truncated" ? " cal-chip-truncated" : ""}`}
                              style={{ "--chip-color": statusColor(e.status) } as React.CSSProperties}
                              onClick={() => { setDayEntries(null); setDrawerEntry(e); }}
                              title={`${e.window_name || e.window_id} — ${e.status}`}
                            >
                              <span className="cal-chip-dot" />
                              <span className="cal-chip-label">{e.window_name || e.window_id}</span>
                            </button>
                          ))}
                          {overflow > 0 && (
                            <button
                              className="cal-chip cal-chip-more"
                              onClick={() => { setDrawerEntry(null); setDayEntries({ date: dateStr, items: dayEs }); }}
                            >
                              +{overflow} more
                            </button>
                          )}
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            </div>

            <div className="cal-legend">
              <span className="cal-legend-item">
                <span className="cal-legend-dot" style={{ background: "var(--badge-green)" }} />
                Successful
              </span>
              <span className="cal-legend-item">
                <span className="cal-legend-dot" style={{ background: "var(--badge-red)" }} />
                Failed
              </span>
              <span className="cal-legend-item">
                <span className="cal-legend-dot" style={{ background: "var(--badge-amber)" }} />
                In Progress
              </span>
              <span className="cal-legend-item">
                <span className="cal-legend-dot" style={{ background: "var(--accent)" }} />
                Scheduled
              </span>
            </div>
          </>
        )}
      </div>

      {/* Single entry detail drawer */}
      <DrawerPanel
        open={isEntryDrawer}
        onClose={() => setDrawerEntry(null)}
        title={drawerEntry?.window_name || drawerEntry?.window_id || ""}
        subtitle={drawerEntry?.execution_id ?? undefined}
        statusBadge={entryStatusBadge}
      >
        <div className="drawer-meta-grid">
          <span className="drawer-meta-key">Date</span>
          <span className="drawer-meta-val">{drawerEntry?.start_time?.slice(0, 10)}</span>
          <span className="drawer-meta-key">Started</span>
          <span className="drawer-meta-val">{drawerEntry ? fmtTime(drawerEntry.start_time) : "—"}</span>
          <span className="drawer-meta-key">Ended</span>
          <span className="drawer-meta-val">{drawerEntry?.end_time ? fmtTime(drawerEntry.end_time) : "—"}</span>
          {!!drawerEntry?.duration_hours && (
            <>
              <span className="drawer-meta-key">MW Duration</span>
              <span className="drawer-meta-val">{drawerEntry.duration_hours}h window</span>
            </>
          )}
        </div>
        <div className="cal-drawer-actions">
          {drawerEntry?.execution_id && onNavigateToExecution && (
            <button
              className="btn-primary"
              onClick={() => { setDrawerEntry(null); onNavigateToExecution(drawerEntry!.window_id); }}
            >
              View in Execution History →
            </button>
          )}
          {drawerEntry?.status === "SCHEDULED" && onNavigateToWindow && (
            <button
              className="btn-secondary"
              onClick={() => { setDrawerEntry(null); onNavigateToWindow(drawerEntry!.window_id, drawerEntry!.window_name); }}
            >
              View Window Details →
            </button>
          )}
        </div>
      </DrawerPanel>

      {/* Day overflow drawer — lists all runs for a day, click → single entry drawer */}
      <DrawerPanel
        open={isDayDrawer}
        onClose={() => setDayEntries(null)}
        title={dayEntries ? `${MONTH_NAMES[month - 1]} ${dayEntries.date.slice(8)}, ${year}` : ""}
        subtitle={dayEntries ? `${dayEntries.items.length} patch run${dayEntries.items.length !== 1 ? "s" : ""}` : undefined}
      >
        <div className="day-entry-list">
          {dayEntries?.items.map(e => (
            <button
              key={e.id}
              className="day-entry-row"
              onClick={() => { setDayEntries(null); setDrawerEntry(e); }}
            >
              <span className="cal-chip-dot" style={{ background: statusColor(e.status), flexShrink: 0, width: 8, height: 8 }} />
              <div className="day-entry-info">
                <div className="day-entry-name">{e.window_name || e.window_id}</div>
                <div className="day-entry-meta">
                  <span style={{ color: statusColor(e.status), fontWeight: 700, fontSize: 10, textTransform: "uppercase" }}>
                    {e.status}
                  </span>
                  {" · "}
                  <span>{fmtTime(e.start_time)}</span>
                </div>
              </div>
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ color: "var(--text-secondary)", flexShrink: 0 }}>
                <polyline points="9 18 15 12 9 6"/>
              </svg>
            </button>
          ))}
        </div>
      </DrawerPanel>
    </div>
  );
}
