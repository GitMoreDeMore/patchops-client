import type { GlobalNotification } from "../notifications";

interface Props {
  notifications: GlobalNotification[];
}

export default function GlobalNotificationBar({ notifications }: Props) {
  if (notifications.length === 0) return null;

  return (
    <div className="global-notif-bar">
      {notifications.map(n => (
        <div key={n.id} className={`global-notif global-notif-${n.severity}`}>
          <NotifIcon severity={n.severity} />
          <span className="global-notif-msg">{n.message}</span>
          {n.actionLabel && n.onAction && (
            <button className="global-notif-action" onClick={n.onAction}>
              {n.actionLabel}
            </button>
          )}
        </div>
      ))}
    </div>
  );
}

function NotifIcon({ severity }: { severity: string }) {
  return (
    <svg className="global-notif-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      {severity === "warning" && <><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></>}
      {severity === "error" && <><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></>}
      {severity === "success" && <><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></>}
      {severity === "info" && <><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></>}
    </svg>
  );
}
