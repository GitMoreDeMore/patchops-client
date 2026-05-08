import React, { useState, useMemo, useRef, useEffect, useCallback } from "react";
import { createPortal } from "react-dom";
import { exportCSV } from "../exportCSV";

interface Column {
  key: string;
  label: string;
  sortable?: boolean;
  filterable?: boolean;
  width?: string;
  defaultHidden?: boolean;
  render?: (value: any, row: Record<string, any>) => React.ReactNode;
  exportValue?: (value: any, row: Record<string, any>) => string;
}

interface Props {
  columns: Column[];
  rows: Record<string, any>[];
  onRowClick?: (row: Record<string, any>) => void;
  emptyMessage?: string;
  rowKey?: string;
  activeRowKey?: string;
  columnToggle?: boolean;
  columnToggleKey?: string;
  pageSize?: number;
  toolbarLeft?: React.ReactNode;
  title?: string;
}

const PAGE_SIZE_DEFAULT = 50;

function FilterIcon({ active }: { active: boolean }) {
  return (
    <svg className={`filter-icon${active ? " active" : ""}`} viewBox="0 0 16 16" width="10" height="10" fill="currentColor">
      <path d="M1.5 1.5h13l-5 6v5l-3 1.5v-6.5z" />
    </svg>
  );
}

function ColumnFilter({ col, options, value, onChange }: {
  col: Column;
  options: string[];
  value: string;
  onChange: (val: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const btnRef = useRef<HTMLSpanElement>(null);
  const dropRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const [pos, setPos] = useState({ top: 0, left: 0 });

  const filtered = search
    ? options.filter(o => o.toLowerCase().includes(search.toLowerCase()))
    : options;

  useEffect(() => {
    if (!open) return;
    function onClickOutside(e: MouseEvent) {
      if (dropRef.current?.contains(e.target as Node)) return;
      if (btnRef.current?.contains(e.target as Node)) return;
      setOpen(false);
    }
    document.addEventListener("mousedown", onClickOutside);
    return () => document.removeEventListener("mousedown", onClickOutside);
  }, [open]);

  useEffect(() => {
    if (open && inputRef.current) inputRef.current.focus();
    if (!open) setSearch("");
  }, [open]);

  function toggle(e: React.MouseEvent) {
    e.stopPropagation();
    if (!open && btnRef.current) {
      const rect = btnRef.current.getBoundingClientRect();
      setPos({ top: rect.bottom + 4, left: rect.left + rect.width / 2 });
    }
    setOpen(o => !o);
  }

  function pick(val: string) {
    onChange(val);
    setOpen(false);
  }

  const dropdown = open ? createPortal(
    <div
      ref={dropRef}
      className="filter-dropdown"
      style={{ top: pos.top, left: pos.left, transform: "translateX(-50%)" }}
      onClick={e => e.stopPropagation()}
    >
      <div className="filter-search-wrap">
        <input
          ref={inputRef}
          className="filter-search"
          type="text"
          placeholder={`Search...`}
          value={search}
          onChange={e => setSearch(e.target.value)}
          onKeyDown={e => {
            if (e.key === "Escape") setOpen(false);
            if (e.key === "Enter" && filtered.length === 1) pick(filtered[0]);
          }}
        />
        {search && (
          <span className="filter-clear" onClick={() => setSearch("")}>&times;</span>
        )}
      </div>
      <div className="filter-options">
        <button
          className={`filter-option${!value ? " selected" : ""}`}
          onClick={() => pick("")}
        >
          All
        </button>
        {filtered.map(opt => (
          <button
            key={opt}
            className={`filter-option${value === opt ? " selected" : ""}`}
            onClick={() => pick(opt)}
          >
            {opt}
          </button>
        ))}
        {filtered.length === 0 && (
          <div className="filter-option filter-empty">No matches</div>
        )}
      </div>
    </div>,
    document.body
  ) : null;

  return (
    <span className="col-filter-wrap">
      <span
        ref={btnRef}
        className={`col-filter-btn${value ? " has-filter" : ""}`}
        onClick={toggle}
        title={`Filter by ${col.label}`}
      >
        <FilterIcon active={!!value} />
      </span>
      {dropdown}
    </span>
  );
}

function ColumnToggle({ columns, hiddenKeys, onToggle }: {
  columns: Column[];
  hiddenKeys: Set<string>;
  onToggle: (key: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const btnRef = useRef<HTMLButtonElement>(null);
  const dropRef = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState({ top: 0, right: 0 });

  useEffect(() => {
    if (!open) return;
    function onClickOutside(e: MouseEvent) {
      if (dropRef.current?.contains(e.target as Node)) return;
      if (btnRef.current?.contains(e.target as Node)) return;
      setOpen(false);
    }
    document.addEventListener("mousedown", onClickOutside);
    return () => document.removeEventListener("mousedown", onClickOutside);
  }, [open]);

  function toggle() {
    if (!open && btnRef.current) {
      const rect = btnRef.current.getBoundingClientRect();
      setPos({ top: rect.bottom + 4, right: window.innerWidth - rect.right });
    }
    setOpen(o => !o);
  }

  const dropdown = open ? createPortal(
    <div ref={dropRef} className="col-toggle-dropdown" style={{ top: pos.top, right: pos.right }}>
      {columns.map(col => (
        <label key={col.key} className="col-toggle-item">
          <input
            type="checkbox"
            checked={!hiddenKeys.has(col.key)}
            onChange={() => onToggle(col.key)}
          />
          {col.label}
        </label>
      ))}
    </div>,
    document.body
  ) : null;

  return (
    <>
      <button ref={btnRef} className="col-toggle-btn" onClick={e => { e.stopPropagation(); toggle(); }} title="Preferences">
        <svg viewBox="0 0 16 16" width="16" height="16" fill="currentColor">
          <path d="M8 4.754a3.246 3.246 0 1 0 0 6.492 3.246 3.246 0 0 0 0-6.492zM5.754 8a2.246 2.246 0 1 1 4.492 0 2.246 2.246 0 0 1-4.492 0z"/>
          <path d="M9.796 1.343c-.527-1.79-3.065-1.79-3.592 0l-.094.319a.873.873 0 0 1-1.255.52l-.292-.16c-1.64-.892-3.433.902-2.54 2.541l.159.292a.873.873 0 0 1-.52 1.255l-.319.094c-1.79.527-1.79 3.065 0 3.592l.319.094a.873.873 0 0 1 .52 1.255l-.16.292c-.892 1.64.901 3.434 2.541 2.54l.292-.159a.873.873 0 0 1 1.255.52l.094.319c.527 1.79 3.065 1.79 3.592 0l.094-.319a.873.873 0 0 1 1.255-.52l.292.16c1.64.893 3.434-.902 2.54-2.541l-.159-.292a.873.873 0 0 1 .52-1.255l.319-.094c1.79-.527 1.79-3.065 0-3.592l-.319-.094a.873.873 0 0 1-.52-1.255l.16-.292c.893-1.64-.902-3.433-2.541-2.54l-.292.159a.873.873 0 0 1-1.255-.52l-.094-.319zm-2.633.283c.246-.835 1.428-.835 1.674 0l.094.319a1.873 1.873 0 0 0 2.693 1.115l.291-.16c.764-.415 1.6.42 1.184 1.185l-.159.292a1.873 1.873 0 0 0 1.116 2.692l.318.094c.835.246.835 1.428 0 1.674l-.319.094a1.873 1.873 0 0 0-1.115 2.693l.16.291c.415.764-.421 1.6-1.185 1.184l-.291-.159a1.873 1.873 0 0 0-2.693 1.116l-.094.318c-.246.835-1.428.835-1.674 0l-.094-.319a1.873 1.873 0 0 0-2.692-1.115l-.292.16c-.764.415-1.6-.421-1.184-1.185l.159-.291A1.873 1.873 0 0 0 1.945 8.93l-.319-.094c-.835-.246-.835-1.428 0-1.674l.319-.094A1.873 1.873 0 0 0 3.06 4.377l-.16-.292c-.415-.764.42-1.6 1.185-1.184l.292.159a1.873 1.873 0 0 0 2.692-1.116l.094-.318z"/>
        </svg>
      </button>
      {dropdown}
    </>
  );
}

export default function DataTable({ columns, rows, onRowClick, emptyMessage = "No data", rowKey, activeRowKey, columnToggle, columnToggleKey, pageSize, toolbarLeft, title }: Props) {
  const [sortKey, setSortKey] = useState("");
  const [sortAsc, setSortAsc] = useState(true);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(() => {
    if (columnToggleKey) {
      const saved = localStorage.getItem(`patchops:pagesize:${columnToggleKey}`);
      if (saved) return parseInt(saved, 10);
    }
    return pageSize ?? PAGE_SIZE_DEFAULT;
  });
  const [filterText, setFilterText] = useState("");
  const [hiddenCols, setHiddenCols] = useState<Set<string>>(() => {
    if (!columnToggle || !columnToggleKey) return new Set();
    const saved = localStorage.getItem(`patchops:cols:${columnToggleKey}`);
    if (saved) return new Set(JSON.parse(saved));
    // Apply defaultHidden on first use
    return new Set(columns.filter(c => c.defaultHidden).map(c => c.key));
  });

  function toggleColumn(key: string) {
    setHiddenCols(prev => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      if (columnToggleKey) {
        localStorage.setItem(`patchops:cols:${columnToggleKey}`, JSON.stringify([...next]));
      }
      return next;
    });
    setColWidths({});
  }

  const visibleColumns = columnToggle ? columns.filter(c => !hiddenCols.has(c.key)) : columns;
  const [colWidths, setColWidths] = useState<Record<string, number>>({});
  const tableRef = useRef<HTMLTableElement>(null);
  const wrapRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ key: string; startX: number; startW: number } | null>(null);

  // Reset manual column widths when the container resizes (e.g. fullscreen toggle)
  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    let prevWidth = el.offsetWidth;
    const ro = new ResizeObserver(entries => {
      const w = entries[0]?.contentRect.width;
      if (w && Math.abs(w - prevWidth) > 20) {
        prevWidth = w;
        setColWidths({});
      }
    });
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const initWidths = useCallback(() => {
    if (!tableRef.current) return;
    const ths = tableRef.current.querySelectorAll<HTMLTableCellElement>("thead th");
    const widths: Record<string, number> = {};
    ths.forEach((th, i) => {
      if (visibleColumns[i]) widths[visibleColumns[i].key] = th.offsetWidth;
    });
    setColWidths(widths);
  }, [visibleColumns]);

  const onResizeStart = useCallback((e: React.MouseEvent, key: string) => {
    e.stopPropagation();
    e.preventDefault();
    if (Object.keys(colWidths).length === 0) initWidths();
    const th = (e.target as HTMLElement).closest("th");
    const startW = th ? th.offsetWidth : 80;
    dragRef.current = { key, startX: e.clientX, startW };

    function onMouseMove(ev: MouseEvent) {
      if (!dragRef.current) return;
      const delta = ev.clientX - dragRef.current.startX;
      const newW = Math.max(40, dragRef.current.startW + delta);
      setColWidths(prev => ({ ...prev, [dragRef.current!.key]: newW }));
    }
    function onMouseUp() {
      dragRef.current = null;
      document.removeEventListener("mousemove", onMouseMove);
      document.removeEventListener("mouseup", onMouseUp);
      document.body.style.cursor = "";
      document.body.style.userSelect = "";
    }
    document.body.style.cursor = "col-resize";
    document.body.style.userSelect = "none";
    document.addEventListener("mousemove", onMouseMove);
    document.addEventListener("mouseup", onMouseUp);
  }, [colWidths, initWidths]);

  const filterOptions = useMemo(() => {
    const opts: Record<string, string[]> = {};
    for (const col of columns) {
      if (!col.filterable) continue;
      const unique = Array.from(new Set(rows.map(r => String(r[col.key] ?? "")))).sort(
        (a, b) => a.localeCompare(b, undefined, { numeric: true })
      );
      opts[col.key] = unique;
    }
    return opts;
  }, [columns, rows]);

  // Text filter across all visible columns
  const textFiltered = useMemo(() => {
    if (!filterText.trim()) return rows;
    const q = filterText.trim().toLowerCase();
    return rows.filter(row =>
      visibleColumns.some(col => String(row[col.key] ?? "").toLowerCase().includes(q))
    );
  }, [rows, filterText, visibleColumns]);

  const filteredRows = useMemo(() => {
    const active = Object.entries(filters).filter(([, v]) => v !== "");
    if (active.length === 0) return textFiltered;
    return textFiltered.filter(row =>
      active.every(([key, val]) => String(row[key] ?? "") === val)
    );
  }, [textFiltered, filters]);

  const sortedRows = useMemo(() => {
    if (!sortKey) return filteredRows;
    return [...filteredRows].sort((a, b) => {
      const aVal = a[sortKey] ?? "";
      const bVal = b[sortKey] ?? "";
      const cmp = String(aVal).localeCompare(String(bVal), undefined, { numeric: true });
      return sortAsc ? cmp : -cmp;
    });
  }, [filteredRows, sortKey, sortAsc]);

  // Pagination
  const totalPages = Math.max(1, Math.ceil(sortedRows.length / perPage));
  const safePage = Math.min(page, totalPages);
  const pagedRows = sortedRows.slice((safePage - 1) * perPage, safePage * perPage);
  const showPagination = sortedRows.length > perPage;

  function changePageSize(size: number) {
    setPerPage(size);
    setPage(1);
    if (columnToggleKey) localStorage.setItem(`patchops:pagesize:${columnToggleKey}`, String(size));
  }

  // Reset to page 1 when filters change
  useEffect(() => { setPage(1); }, [filterText, filters]);

  function toggleSort(key: string) {
    if (sortKey === key) {
      setSortAsc(a => !a);
    } else {
      setSortKey(key);
      setSortAsc(true);
    }
  }

  function setFilter(key: string, value: string) {
    setFilters(prev => ({ ...prev, [key]: value }));
  }

  const hasActiveFilters = Object.values(filters).some(v => v !== "") || filterText.trim() !== "";
  const showToolbar = rows.length > perPage || columnToggle || title;

  function handleExport() {
    exportCSV(columns, sortedRows, columnToggleKey || "export");
  }

  return (
    <div className="table-outer">
      {showToolbar && <div className="table-toolbar">
        <div className="table-toolbar-left">
          {title && <span className="table-title">{title} ({sortedRows.length})</span>}
          {toolbarLeft}
          <div className="table-filter-input-wrap">
            <svg className="table-filter-search-icon" viewBox="0 0 16 16" width="12" height="12" fill="currentColor">
              <path d="M11.742 10.344a6.5 6.5 0 1 0-1.397 1.398h-.001l3.85 3.85a1 1 0 0 0 1.415-1.414l-3.85-3.85zm-5.242.156a5 5 0 1 1 0-10 5 5 0 0 1 0 10z"/>
            </svg>
            <input
              className="table-filter-input"
              type="text"
              placeholder="Filter..."
              value={filterText}
              onChange={e => setFilterText(e.target.value)}
            />
            {filterText && (
              <span className="table-filter-clear" onClick={() => setFilterText("")}>&times;</span>
            )}
          </div>
          {hasActiveFilters && (
            <span className="table-filter-count">{filteredRows.length} of {rows.length}</span>
          )}
        </div>
        <div className="table-toolbar-right">
          <div className="table-pagination">
            <select
              className="table-page-size"
              value={perPage}
              onChange={e => changePageSize(Number(e.target.value))}
            >
              {[10, 25, 50, 100].map(n => (
                <option key={n} value={n}>{n} / page</option>
              ))}
            </select>
            <button
              className="table-page-btn"
              disabled={safePage <= 1}
              onClick={() => setPage(p => Math.max(1, p - 1))}
            >&lsaquo;</button>
            <span className="table-page-info">{safePage} of {totalPages}</span>
            <button
              className="table-page-btn"
              disabled={safePage >= totalPages}
              onClick={() => setPage(p => Math.min(totalPages, p + 1))}
            >&rsaquo;</button>
          </div>
          <button className="table-export-btn" onClick={handleExport} title="Export to CSV">
            <svg viewBox="0 0 16 16" width="14" height="14" fill="currentColor">
              <path d="M8 12l-4-4h2.5V2h3v6H12L8 12z"/>
              <path d="M2 13h12v1.5H2z"/>
            </svg>
          </button>
          {columnToggle && (
            <ColumnToggle columns={columns} hiddenKeys={hiddenCols} onToggle={toggleColumn} />
          )}
        </div>
      </div>}
      <div className="table-wrap" ref={wrapRef}>
      <table ref={tableRef}>
        <thead>
          <tr>
            {visibleColumns.map((col) => (
              <th
                key={col.key}
                style={colWidths[col.key] ? { width: `${colWidths[col.key]}px` } : col.width ? { minWidth: col.width } : undefined}
                className={col.sortable ? "sortable" : ""}
                onClick={() => col.sortable && toggleSort(col.key)}
              >
                <span className="th-content">
                  {col.label}
                  {col.sortable && sortKey === col.key && (
                    <span className="sort-arrow">{sortAsc ? "▲" : "▼"}</span>
                  )}
                  {col.filterable && filterOptions[col.key]?.length > 1 && (
                    <ColumnFilter
                      col={col}
                      options={filterOptions[col.key]}
                      value={filters[col.key] ?? ""}
                      onChange={v => setFilter(col.key, v)}
                    />
                  )}
                </span>
                <div className="col-divider" />
                <div className="resize-handle" onMouseDown={e => onResizeStart(e, col.key)} />
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {pagedRows.length === 0 ? (
            <tr>
              <td colSpan={visibleColumns.length} className="empty">{emptyMessage}</td>
            </tr>
          ) : (
            pagedRows.map((row, i) => {
              const isActive = rowKey && activeRowKey && row[rowKey] === activeRowKey;
              return (
              <tr
                key={rowKey ? row[rowKey] : i}
                className={`${onRowClick ? "clickable" : ""}${isActive ? " active-row" : ""}`}
                onClick={() => onRowClick?.(row)}
              >
                {visibleColumns.map(col => (
                  <td key={col.key}>{col.render ? col.render(row[col.key], row) : (row[col.key] ?? "")}</td>
                ))}
              </tr>
              );
            })
          )}
        </tbody>
      </table>
      </div>
    </div>
  );
}
