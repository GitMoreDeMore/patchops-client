import { useState, useRef, useEffect } from "react";
import { invoke } from "../wails";
import type { TabId } from "../types";

interface SearchResult {
  category: string;
  id: string;
  title: string;
  subtitle: string;
  nav_tab: string;
  nav_context: string | null;
}

interface Props {
  onNavigate: (tab: TabId, context?: any) => void;
}

function categoryLabel(cat: string): string {
  switch (cat) {
    case "instance": return "Instance";
    case "maintenance_window": return "Maint. Window";
    case "baseline": return "Baseline";
    case "resource_group": return "Res. Group";
    case "execution": return "Execution";
    default: return cat;
  }
}

function ResultIcon({ icon }: { icon: string }) {
  const isServer = icon === "server";
  const isWrench = icon === "wrench";
  const isClipboard = icon === "clipboard";
  const isFolder = icon === "folder";
  const isClock = icon === "clock";
  const isOther = !isServer && !isWrench && !isClipboard && !isFolder && !isClock;
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      {isServer && <><rect x="2" y="2" width="20" height="8" rx="2"/><rect x="2" y="14" width="20" height="8" rx="2"/><circle cx="6" cy="6" r="1"/><circle cx="6" cy="18" r="1"/></>}
      {isWrench && <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>}
      {isClipboard && <><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><rect x="8" y="2" width="8" height="4" rx="1"/></>}
      {isFolder && <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>}
      {isClock && <><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></>}
      {isOther && <><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></>}
    </svg>
  );
}

function categoryIcon(cat: string): string {
  switch (cat) {
    case "instance": return "server";
    case "maintenance_window": return "wrench";
    case "baseline": return "clipboard";
    case "resource_group": return "folder";
    case "execution": return "clock";
    default: return "search";
  }
}

const CATEGORY_COLORS: Record<string, string> = {
  instance: "#3b82f6",
  baseline: "#8b5cf6",
  resource_group: "#10b981",
  maintenance_window: "#f59e0b",
  execution: "#ef4444",
};

export default function SearchBar({ onNavigate }: Props) {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult[]>([]);
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [selectedIndex, setSelectedIndex] = useState(-1);
  const inputEl = useRef<HTMLInputElement>(null);
  const wrapperEl = useRef<HTMLDivElement>(null);
  const debounceTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (wrapperEl.current && !wrapperEl.current.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    document.addEventListener("click", handleClickOutside, true);
    return () => document.removeEventListener("click", handleClickOutside, true);
  }, []);

  function handleInput(value: string) {
    if (debounceTimer.current) clearTimeout(debounceTimer.current);
    if (value.length < 2) {
      setResults([]);
      setOpen(false);
      return;
    }
    debounceTimer.current = setTimeout(() => doSearch(value), 150);
  }

  async function doSearch(q: string) {
    if (q.length < 2) return;
    setLoading(true);
    try {
      const r = await invoke<SearchResult[]>("global_search", { query: q });
      setResults(r);
      setOpen(r.length > 0);
      setSelectedIndex(-1);
    } catch (_) {
      setResults([]);
    } finally {
      setLoading(false);
    }
  }

  function selectResult(r: SearchResult) {
    setOpen(false);
    setQuery("");
    setResults([]);
    if (r.nav_tab === "server-detail" && r.nav_context) {
      onNavigate(r.nav_tab as TabId, { instanceId: r.nav_context });
    } else if (r.nav_tab === "baseline-detail" && r.nav_context) {
      onNavigate(r.nav_tab as TabId, { baselineId: r.nav_context });
    } else if (r.nav_tab === "document-detail" && r.nav_context) {
      onNavigate(r.nav_tab as TabId, { documentName: r.nav_context });
    } else if (r.nav_context) {
      onNavigate(r.nav_tab as TabId, { expandId: r.nav_context });
    } else {
      onNavigate(r.nav_tab as TabId);
    }
  }

  function onKeydown(e: React.KeyboardEvent) {
    if (!open) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setSelectedIndex(i => Math.min(i + 1, results.length - 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setSelectedIndex(i => Math.max(i - 1, 0));
    } else if (e.key === "Enter" && selectedIndex >= 0) {
      e.preventDefault();
      selectResult(results[selectedIndex]);
    } else if (e.key === "Escape") {
      setOpen(false);
      inputEl.current?.blur();
    }
  }

  return (
    <div className="search-wrapper" ref={wrapperEl}>
      <div className="search-input-wrap">
        <svg className="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
        </svg>
        <input
          ref={inputEl}
          className="search-input"
          type="text"
          placeholder="Search instances, windows, baselines..."
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            handleInput(e.target.value);
          }}
          onKeyDown={onKeydown}
          onFocus={() => { if (results.length > 0) setOpen(true); }}
        />
        {query && (
          <button className="search-clear" onClick={() => { setQuery(""); setResults([]); setOpen(false); }}>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>
            </svg>
          </button>
        )}
      </div>
      {open && (
        <div className="search-dropdown">
          {results.map((result, i) => (
            <button
              key={result.id}
              className={`search-result${i === selectedIndex ? " highlighted" : ""}`}
              onClick={() => selectResult(result)}
              onMouseEnter={() => setSelectedIndex(i)}
            >
              <div className="result-icon" style={{ color: CATEGORY_COLORS[result.category] || "#6b7280" }}>
                <ResultIcon icon={categoryIcon(result.category)} />
              </div>
              <div className="result-content">
                <div className="result-title">{result.title}</div>
                <div className="result-subtitle">{result.subtitle}</div>
              </div>
              <span className="result-category" style={{ color: CATEGORY_COLORS[result.category] || "#6b7280", borderColor: CATEGORY_COLORS[result.category] || "#6b7280" }}>{categoryLabel(result.category)}</span>
            </button>
          ))}
          {results.length === 0 && !loading && (
            <div className="no-results">No results</div>
          )}
        </div>
      )}
    </div>
  );
}
