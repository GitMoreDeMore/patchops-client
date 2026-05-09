interface Props {
  status: string;
}

type StatusInfo = { color: string; icon: JSX.Element; label: string };

function resolve(status: string): StatusInfo {
  const s = status.toLowerCase().replace(/[_-]/g, "");

  // EC2 instance states — simple dot indicator
  if (s === "running" || s === "stopped" || s === "terminated" || s === "stopping" || s === "shuttingdown") {
    const dotColor = s === "running" ? "var(--badge-green)" : s === "stopping" || s === "shuttingdown" ? "var(--badge-amber)" : "var(--badge-red)";
    return {
      color: dotColor,
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 14 14">
          <circle cx="7" cy="7" r="4" fill="currentColor" />
        </svg>
      ),
    };
  }

  // Online / Success / Compliant / Installed
  if (s === "online" || s === "success" || s === "compliant" || s === "installed" || s === "installedother") {
    return {
      color: "var(--badge-green)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14" />
          <polyline points="22 4 12 14.01 9 11.01" />
        </svg>
      ),
    };
  }

  // Offline / Failed / TimedOut / NonCompliant / Missing
  if (s === "offline" || s === "failed" || s === "timedout" || s === "noncompliant" || s === "missing") {
    return {
      color: "var(--badge-red)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <line x1="15" y1="9" x2="9" y2="15" />
          <line x1="9" y1="9" x2="15" y2="15" />
        </svg>
      ),
    };
  }

  // InProgress / Pending
  if (s === "inprogress" || s === "pending") {
    return {
      color: "var(--badge-amber)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <polyline points="12 6 12 12 16 14" />
        </svg>
      ),
    };
  }

  // Enabled
  if (s === "enabled") {
    return {
      color: "var(--badge-green)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="20 6 9 17 4 12" />
        </svg>
      ),
    };
  }

  // Disabled
  if (s === "disabled") {
    return {
      color: "var(--badge-red)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <line x1="4.93" y1="4.93" x2="19.07" y2="19.07" />
        </svg>
      ),
    };
  }

  // Unmanaged (no SSM agent)
  if (s === "unmanaged") {
    return {
      color: "var(--badge-dark-red)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
          <line x1="12" y1="8" x2="12" y2="12" />
          <line x1="12" y1="16" x2="12.01" y2="16" />
        </svg>
      ),
    };
  }

  // Package upgrade statuses
  if (s === "uptodate") {
    return {
      color: "var(--badge-green)",
      label: "Up to Date",
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="20 6 9 17 4 12" />
        </svg>
      ),
    };
  }
  if (s === "notinstalled") {
    return {
      color: "var(--badge-red)",
      label: "Not Installed",
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <line x1="15" y1="9" x2="9" y2="15" />
          <line x1="9" y1="9" x2="15" y2="15" />
        </svg>
      ),
    };
  }
  if (s === "outdated") {
    return {
      color: "var(--badge-amber)",
      label: "Outdated",
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <line x1="12" y1="16" x2="12" y2="8" />
          <polyline points="8 12 12 8 16 12" />
        </svg>
      ),
    };
  }
  if (s === "managed") {
    return {
      color: "var(--badge-amber)",
      label: "Managed",
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <polyline points="12 6 12 12 16 14" />
        </svg>
      ),
    };
  }
  // Outdated version arrow (e.g. "23.01 → 24.09")
  if (status.includes("→")) {
    return {
      color: "var(--badge-amber)",
      label: status,
      icon: (
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <line x1="12" y1="16" x2="12" y2="8" />
          <polyline points="8 12 12 8 16 12" />
        </svg>
      ),
    };
  }

  // Unknown / default
  return {
    color: "var(--badge-gray)",
    label: status,
    icon: (
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
        <circle cx="12" cy="12" r="10" />
        <line x1="12" y1="16" x2="12" y2="12" />
        <line x1="12" y1="8" x2="12.01" y2="8" />
      </svg>
    ),
  };
}

export default function StatusIndicator({ status }: Props) {
  if (!status) return <span className="status-indicator" style={{ color: "var(--badge-gray)" }}>—</span>;
  const { color, icon, label } = resolve(status);
  return (
    <span className="status-indicator" style={{ color }}>
      {icon}
      {label}
    </span>
  );
}
