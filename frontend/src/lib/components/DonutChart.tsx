import { useMemo, useState } from "react";

interface Segment {
  label: string;
  value: number;
  color: string;
}

interface Props {
  title: string;
  segments: Segment[];
}

const CHART_COLORS = [
  "var(--accent)",
  "var(--badge-green)",
  "var(--badge-red)",
  "var(--badge-amber)",
  "#8b5cf6",
  "#06b6d4",
  "#ec4899",
  "#f97316",
  "#64748b",
  "#a3e635",
  "#14b8a6",
  "#e879f9",
];

export function getChartColor(index: number): string {
  return CHART_COLORS[index % CHART_COLORS.length];
}

const R = 38;
const STROKE = 12;

export default function DonutChart({ title, segments }: Props) {
  const total = useMemo(() => segments.reduce((s, seg) => s + seg.value, 0), [segments]);
  const [hovered, setHovered] = useState<number | null>(null);

  const arcs = useMemo(() => {
    if (total === 0) return [];
    const circumference = 2 * Math.PI * R;
    let angleSoFar = 0;
    return segments
      .filter(s => s.value > 0)
      .map(seg => {
        const pct = seg.value / total;
        const dash = pct * circumference;
        const startAngle = angleSoFar;
        angleSoFar += pct * 360;
        return { ...seg, dash, gap: circumference - dash, offset: (startAngle / 360) * circumference, pct };
      });
  }, [segments, total]);

  const hoveredArc = hovered !== null ? arcs[hovered] : null;

  return (
    <div className="donut-chart">
      <div className="donut-title">{title}</div>
      <div className="donut-hover-label">
        {hoveredArc ? (
          <><span className="donut-hover-dot" style={{ background: hoveredArc.color }} />{hoveredArc.label} ({hoveredArc.value})</>
        ) : (
          <span className="donut-hover-placeholder">&nbsp;</span>
        )}
      </div>
      <svg viewBox="0 0 100 100" className="donut-svg">
        {total === 0 ? (
          <circle cx="50" cy="50" r={R} fill="none" stroke="var(--border)" strokeWidth={STROKE} />
        ) : (
          arcs.map((arc, i) => (
            <circle
              key={i}
              cx="50" cy="50" r={R}
              fill="none"
              stroke={arc.color}
              strokeWidth={hovered === i ? STROKE + 3 : STROKE}
              strokeDasharray={`${arc.dash} ${arc.gap}`}
              strokeDashoffset={-arc.offset}
              transform="rotate(-90 50 50)"
              style={{ cursor: "pointer", transition: "stroke-width 0.15s" }}
              onMouseEnter={() => setHovered(i)}
              onMouseLeave={() => setHovered(null)}
            />
          ))
        )}
      </svg>
      <div className="donut-legend">
        {arcs.map((seg, i) => (
          <div
            key={i}
            className={`donut-legend-item${hovered === i ? " active" : ""}`}
            onMouseEnter={() => setHovered(i)}
            onMouseLeave={() => setHovered(null)}
          >
            <span className="donut-legend-dot" style={{ background: seg.color }} />
            <span className="donut-legend-label">{seg.label}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
