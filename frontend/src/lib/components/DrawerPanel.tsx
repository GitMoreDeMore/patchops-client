import { useEffect, useRef, useState, useCallback } from "react";

interface Props {
  open: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  statusBadge?: React.ReactNode;
  children: React.ReactNode;
}

const MIN_WIDTH = 340;
const MAX_WIDTH_RATIO = 0.85;
const DEFAULT_WIDTH = 440;

export default function DrawerPanel({ open, onClose, title, subtitle, statusBadge, children }: Props) {
  const drawerRef = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(DEFAULT_WIDTH);
  const dragRef = useRef<{ startX: number; startW: number } | null>(null);

  // Close on Escape
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape" && open) onClose();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  const onResizeStart = useCallback((e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    dragRef.current = { startX: e.clientX, startW: width };

    function onMouseMove(ev: MouseEvent) {
      if (!dragRef.current) return;
      const delta = dragRef.current.startX - ev.clientX;
      const maxW = window.innerWidth * MAX_WIDTH_RATIO;
      const newW = Math.min(maxW, Math.max(MIN_WIDTH, dragRef.current.startW + delta));
      setWidth(newW);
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
  }, [width]);

  return (
    <>
    {open && <div className="drawer-backdrop" onMouseDown={(e) => { e.stopPropagation(); e.preventDefault(); onClose(); }} />}
    <div
      ref={drawerRef}
      className={`drawer-panel${open ? " drawer-open" : ""}`}
      style={{ width: `${width}px` }}
      aria-hidden={!open}
    >
      <div className="drawer-resize-handle" onMouseDown={onResizeStart} />
      <div className="drawer-header">
        <div className="drawer-title-area">
          <span className="drawer-title">{title}</span>
          {statusBadge && <span className="drawer-status">{statusBadge}</span>}
          {subtitle && <span className="drawer-subtitle">{subtitle}</span>}
        </div>
        <button className="drawer-close" onClick={onClose} title="Close (Esc)">
          <svg width="12" height="12" viewBox="0 0 12 12">
            <line x1="0" y1="0" x2="12" y2="12" stroke="currentColor" strokeWidth="1.5"/>
            <line x1="12" y1="0" x2="0" y2="12" stroke="currentColor" strokeWidth="1.5"/>
          </svg>
        </button>
      </div>
      <div className="drawer-body">
        {children}
      </div>
    </div>
    </>
  );
}
