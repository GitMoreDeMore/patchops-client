interface Crumb {
  label: string;
  onClick?: () => void;
}

interface Props {
  items: Crumb[];
}

export default function Breadcrumb({ items }: Props) {
  if (items.length === 0) return null;
  return (
    <nav className="breadcrumb-bar">
      {items.map((item, i) => {
        const isLast = i === items.length - 1;
        return (
          <span key={i} className="breadcrumb-item">
            {i > 0 && (
              <svg className="breadcrumb-sep" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="9 18 15 12 9 6" />
              </svg>
            )}
            {isLast ? (
              <span className="breadcrumb-current">{item.label}</span>
            ) : (
              <button className="breadcrumb-link" onClick={item.onClick}>{item.label}</button>
            )}
          </span>
        );
      })}
    </nav>
  );
}
