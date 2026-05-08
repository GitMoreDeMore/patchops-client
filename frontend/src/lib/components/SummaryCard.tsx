interface Props {
  label: string;
  value: number | string;
  color?: "default" | "green" | "red" | "dark-red" | "amber" | "blue";
}

const colorMap: Record<string, string> = {
  default: "var(--text-primary)",
  green: "var(--badge-green)",
  red: "var(--badge-red)",
  "dark-red": "var(--badge-dark-red)",
  amber: "var(--badge-amber)",
  blue: "var(--accent)",
};

export default function SummaryCard({ label, value, color = "default" }: Props) {
  return (
    <div className="card">
      <div className="card-value" style={{ color: colorMap[color] }}>{value}</div>
      <div className="card-label">{label}</div>
    </div>
  );
}
