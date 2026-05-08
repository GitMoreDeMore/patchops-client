interface Props {
  error: string;
  onDismiss?: () => void;
}

export default function ErrorBanner({ error, onDismiss }: Props) {
  if (!error) return null;
  return (
    <div className="error-banner">
      <span className="error-text">{error}</span>
      {onDismiss && (
        <button className="dismiss" onClick={onDismiss}>&times;</button>
      )}
    </div>
  );
}
