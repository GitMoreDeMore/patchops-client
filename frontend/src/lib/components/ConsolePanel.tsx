import { useEffect, useRef } from "react";

interface LogEntry {
  timestamp: string;
  type: string;
  message: string;
}

interface Props {
  logs: LogEntry[];
  visible?: boolean;
  onToggle: () => void;
  height?: number;
  onResizeStart?: (e: React.MouseEvent) => void;
}

function typeColor(type: string): string {
  switch (type) {
    case "cmd": return "var(--accent)";
    case "ok": return "var(--badge-green)";
    case "err": return "var(--badge-red)";
    case "event": return "var(--badge-amber)";
    default: return "var(--text-secondary)";
  }
}

function typeLabel(type: string): string {
  switch (type) {
    case "cmd": return "CMD";
    case "ok": return " OK";
    case "err": return "ERR";
    case "event": return "EVT";
    default: return "LOG";
  }
}

export default function ConsolePanel({ logs, visible = true, onToggle, height = 180, onResizeStart }: Props) {
  const consoleEl = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (logs.length && consoleEl.current) {
      consoleEl.current.scrollTop = consoleEl.current.scrollHeight;
    }
  }, [logs]);

  return (
    <div
      className={`console-wrapper${!visible ? " collapsed" : ""}`}
      style={visible ? { height, position: "relative" } : undefined}
    >
      {visible && onResizeStart && <div className="resize-handle-h" onMouseDown={onResizeStart} />}
      <button className="console-toggle" onClick={onToggle}>
        <svg className="toggle-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/>
        </svg>
        <span>Event Log</span>
        <span className="log-count">{logs.length}</span>
        <svg className={`chevron${!visible ? " up" : ""}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <polyline points="6 9 12 15 18 9"/>
        </svg>
      </button>
      {visible && (
        <div className="console-body" ref={consoleEl}>
          {logs.length === 0 ? (
            <div className="console-empty">No activity yet</div>
          ) : (
            logs.map((log, i) => (
              <div key={i} className="log-line">
                <span className="log-time">{log.timestamp}</span>
                <span className="log-type" style={{ color: typeColor(log.type) }}>[{typeLabel(log.type)}]</span>
                <span className="log-msg">{log.message}</span>
              </div>
            ))
          )}
        </div>
      )}
    </div>
  );
}
