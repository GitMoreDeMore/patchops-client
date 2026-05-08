import { useState } from "react";
import type { PageNotification } from "../notifications";

interface Props {
  notices: PageNotification[];
  onDismiss: (id: string) => void;
}

export default function PageNotices({ notices, onDismiss }: Props) {
  if (notices.length === 0) return null;

  return (
    <div className="page-notices">
      {notices.map(n => (
        <PageNotice key={n.id} notice={n} onDismiss={() => onDismiss(n.id)} />
      ))}
    </div>
  );
}

function PageNotice({ notice, onDismiss }: { notice: PageNotification; onDismiss: () => void }) {
  const [leaving, setLeaving] = useState(false);

  function dismiss() {
    setLeaving(true);
    setTimeout(onDismiss, 200);
  }

  return (
    <div className={`page-notice page-notice-${notice.severity}${leaving ? " page-notice-leaving" : ""}`}>
      <NoticeIcon severity={notice.severity} />
      <div className="page-notice-body">
        <span className="page-notice-title">{notice.title}</span>
        {" "}
        <span className="page-notice-msg">{notice.message}</span>
        {notice.actionLabel && notice.onAction && (
          <button className="page-notice-link" onClick={notice.onAction}>
            {notice.actionLabel} →
          </button>
        )}
      </div>
      <button className="page-notice-close" onClick={dismiss} title="Dismiss">
        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>
        </svg>
      </button>
    </div>
  );
}

function NoticeIcon({ severity }: { severity: string }) {
  return (
    <svg className="page-notice-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      {severity === "warning" && <><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></>}
      {severity === "error" && <><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></>}
      {severity === "success" && <><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></>}
      {severity === "info" && <><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></>}
    </svg>
  );
}
