// ─── Notification types ───────────────────────────────────────────────────────
//
// GlobalNotification: persistent, shown across the whole app (below header).
//   Not dismissible. Cleared programmatically when condition resolves.
//
// PageNotification: dismissible, shown on a specific page.
//   Dismissed ID persisted to sessionStorage so refresh-within-session
//   doesn't re-show it, but new app launch does.

export type NotificationSeverity = "info" | "warning" | "error" | "success";

export interface GlobalNotification {
  id: string;
  severity: NotificationSeverity;
  message: string;
  /** Label for the CTA button (optional) */
  actionLabel?: string;
  /** Callback when CTA button is clicked */
  onAction?: () => void;
}

export interface PageNotification {
  id: string;
  severity: NotificationSeverity;
  title: string;
  message: string;
  /** Label for an optional inline action link */
  actionLabel?: string;
  onAction?: () => void;
}
