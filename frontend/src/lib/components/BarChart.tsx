interface Bar {
  label: string;
  value: number;
  color: string;
}

interface Props {
  title: string;
  bars: Bar[];
}

export default function BarChart({ title, bars }: Props) {
  const total = bars.reduce((s, b) => s + b.value, 0) || 1;

  return (
    <div className="bar-chart">
      <div className="bar-chart-title">{title}</div>
      <div className="bar-chart-rows">
        {bars.map((bar, i) => {
          const pct = Math.round((bar.value / total) * 100);
          return (
            <div key={i} className="bar-chart-row">
              <span className="bar-chart-tooltip">
                <span className="compliance-tooltip-dot" style={{ background: bar.color }} />
                <span className="compliance-tooltip-label">{bar.label}: {bar.value}</span>
                <span className="compliance-tooltip-pct">{pct}% of fleet</span>
              </span>
              <div className="bar-chart-row-header">
                <span className="bar-chart-label">{bar.label}</span>
                <span className="bar-chart-value">{bar.value}</span>
              </div>
              <div className="bar-chart-track">
                <div
                  className="bar-chart-fill"
                  style={{ width: `${pct}%`, background: bar.color }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
