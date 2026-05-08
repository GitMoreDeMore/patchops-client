export interface ExportColumn {
  key: string;
  label: string;
  exportValue?: (value: any, row: Record<string, any>) => string;
}

export function exportCSV(
  columns: ExportColumn[],
  rows: Record<string, any>[],
  filenamePrefix: string,
) {
  const ts = new Date().toISOString().replace(/[:.]/g, "-").slice(0, 19);
  const header = columns.map(c => `"${c.label.replace(/"/g, '""')}"`).join(",");
  const body = rows.map(row =>
    columns.map(c => {
      const raw = row[c.key] ?? "";
      const val = c.exportValue ? c.exportValue(raw, row) : String(raw);
      return `"${val.replace(/"/g, '""')}"`;
    }).join(",")
  ).join("\n");
  const csv = header + "\n" + body;
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `${filenamePrefix}_${ts}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}
