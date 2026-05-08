import { useState, useRef, useEffect } from "react";

interface Option {
  value: string;
  label: string;
}

interface Props {
  options: Option[];
  value?: string;
  placeholder?: string;
  disabled?: boolean;
  onchange?: (value: string) => void;
}

export default function Dropdown({ options, value = "", placeholder = "Select...", disabled = false, onchange }: Props) {
  const [open, setOpen] = useState(false);
  const dropdownEl = useRef<HTMLDivElement>(null);

  const selectedLabel = options.find(o => o.value === value)?.label || placeholder;

  useEffect(() => {
    if (!open) return;
    function handleClickOutside(e: MouseEvent) {
      if (dropdownEl.current && !dropdownEl.current.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    function handleKeydown(e: KeyboardEvent) {
      if (e.key === "Escape") setOpen(false);
    }
    document.addEventListener("click", handleClickOutside, true);
    document.addEventListener("keydown", handleKeydown);
    return () => {
      document.removeEventListener("click", handleClickOutside, true);
      document.removeEventListener("keydown", handleKeydown);
    };
  }, [open]);

  function select(val: string) {
    setOpen(false);
    if (val !== value) onchange?.(val);
  }

  return (
    <div className={`dropdown${disabled ? " disabled" : ""}`} ref={dropdownEl}>
      <button
        className={`dropdown-trigger${open ? " open" : ""}`}
        onClick={() => { if (!disabled) setOpen(o => !o); }}
        disabled={disabled}
      >
        <span className={`dropdown-label${!value ? " placeholder" : ""}`}>{selectedLabel}</span>
        <svg className={`dropdown-chevron${open ? " open" : ""}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="6 9 12 15 18 9"/>
        </svg>
      </button>
      {open && (
        <div className="dropdown-menu">
          {options.map(opt => (
            <button
              key={opt.value}
              className={`dropdown-item${opt.value === value ? " selected" : ""}`}
              onClick={() => select(opt.value)}
            >
              {opt.label}
              {opt.value === value && (
                <svg className="check-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                  <polyline points="20 6 9 17 4 12"/>
                </svg>
              )}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
