/**
 * CSV / PDF export helpers for the ops tax detailed report.
 */

type YearlyPayload = {
  year: number;
  basis: string;
  from: string;
  to: string;
  total_proceeds: number;
  total_profit: number;
  total_tax: number;
  total_tds: number;
  currency: string;
};

type MonthlyRow = {
  month_start: string;
  proceeds: number;
  profit: number;
  tax: number;
  tds: number;
  currency: string;
};

type RealizedApiRow = {
  Asset: string;
  SellEntryID: string;
  BuyEntryID: string;
  MatchedQtyText: string;
  ProceedsPaise: number;
  CostPaise: number;
  FeePaise: number;
  ProfitPaise: number;
  TaxPaise: number;
  TDSPaise: number;
  SellOccurredAt: string;
  BuyOccurredAt: string;
};

function csvEscape(cell: string): string {
  if (/[",\n\r]/.test(cell)) {
    return `"${cell.replace(/"/g, '""')}"`;
  }
  return cell;
}

function rowToLine(cells: string[]): string {
  return cells.map(csvEscape).join(",");
}

/** Excel-friendly UTF-8 CSV with BOM. */
export function buildTaxDetailedReportCsv(
  yearly: YearlyPayload,
  monthly: MonthlyRow[],
  realized: RealizedApiRow[],
  generatedAtIso: string
): string {
  const lines: string[] = [];
  lines.push(rowToLine(["Tax detailed report"]));
  lines.push(rowToLine(["Generated at", generatedAtIso]));
  lines.push("");
  lines.push(rowToLine(["Yearly summary"]));
  lines.push(
    rowToLine([
      "year",
      "basis",
      "period_from",
      "period_to",
      "currency",
      "total_proceeds_paise",
      "total_profit_paise",
      "total_tax_paise",
      "total_tds_paise",
    ])
  );
  lines.push(
    rowToLine([
      String(yearly.year),
      yearly.basis,
      yearly.from,
      yearly.to,
      yearly.currency,
      String(yearly.total_proceeds),
      String(yearly.total_profit),
      String(yearly.total_tax),
      String(yearly.total_tds),
    ])
  );
  lines.push("");
  lines.push(rowToLine(["Monthly breakdown"]));
  lines.push(
    rowToLine([
      "month_start",
      "proceeds_paise",
      "profit_paise",
      "tax_paise",
      "tds_paise",
      "currency",
    ])
  );
  for (const m of monthly) {
    lines.push(
      rowToLine([
        m.month_start,
        String(m.proceeds),
        String(m.profit),
        String(m.tax),
        String(m.tds),
        m.currency,
      ])
    );
  }
  lines.push("");
  lines.push(rowToLine(["Per-match realized (FIFO)"]));
  lines.push(
    rowToLine([
      "asset",
      "sell_entry_id",
      "buy_entry_id",
      "qty",
      "proceeds_paise",
      "cost_paise",
      "fee_paise",
      "profit_paise",
      "tax_paise",
      "tds_paise",
      "sell_occurred_at",
      "buy_occurred_at",
    ])
  );
  for (const r of realized) {
    lines.push(
      rowToLine([
        r.Asset,
        r.SellEntryID,
        r.BuyEntryID,
        r.MatchedQtyText,
        String(r.ProceedsPaise),
        String(r.CostPaise),
        String(r.FeePaise),
        String(r.ProfitPaise),
        String(r.TaxPaise),
        String(r.TDSPaise),
        r.SellOccurredAt,
        r.BuyOccurredAt,
      ])
    );
  }
  return "\uFEFF" + lines.join("\r\n");
}

export function downloadTextFile(filename: string, content: string, mime: string) {
  const blob = new Blob([content], { type: mime });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.rel = "noopener";
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}

function fmtRupeeFromPaise(paise: number): string {
  return (paise / 100).toLocaleString("en-IN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

type DocWithAutoTable = {
  lastAutoTable?: { finalY: number };
};

function autoTableFinalY(doc: object, fallback: number): number {
  const d = doc as DocWithAutoTable;
  return d.lastAutoTable?.finalY ?? fallback;
}

/** Builds a multi-page PDF (browser download). */
export async function downloadTaxDetailedReportPdf(
  yearly: YearlyPayload,
  monthly: MonthlyRow[],
  realized: RealizedApiRow[],
  generatedAtIso: string
): Promise<void> {
  const [{ default: jsPDF }, { default: autoTable }] = await Promise.all([
    import("jspdf"),
    import("jspdf-autotable"),
  ]);

  const doc = new jsPDF({ orientation: "portrait", unit: "mm", format: "a4" });
  const pageW = doc.internal.pageSize.getWidth();
  let y = 14;

  doc.setFontSize(16);
  doc.text("Tax detailed report", 14, y);
  y += 8;
  doc.setFontSize(9);
  doc.setTextColor(80);
  doc.text(`Generated: ${generatedAtIso}`, 14, y);
  doc.text(
    `Period: ${yearly.from} to ${yearly.to} (${yearly.basis}, year ${yearly.year})`,
    14,
    y + 4
  );
  doc.text(
    "Informational only — not legal advice. Amounts from tax engine (INR paise internally).",
    14,
    y + 8
  );
  doc.setTextColor(0);
  y += 18;

  doc.setFontSize(11);
  doc.text("Summary", 14, y);
  y += 4;
  autoTable(doc, {
    startY: y,
    head: [["Metric", "Amount (INR)"]],
    body: [
      ["Sell proceeds", fmtRupeeFromPaise(yearly.total_proceeds)],
      ["Realized profit (FIFO)", fmtRupeeFromPaise(yearly.total_profit)],
      ["Tax on gains (30%)", fmtRupeeFromPaise(yearly.total_tax)],
      ["TDS (engine)", fmtRupeeFromPaise(yearly.total_tds)],
    ],
    styles: { fontSize: 9 },
    headStyles: { fillColor: [66, 85, 120] },
    margin: { left: 14, right: 14 },
  });
  y = autoTableFinalY(doc, y) + 10;

  if (y > 240) {
    doc.addPage();
    y = 14;
  }
  doc.setFontSize(11);
  doc.text("Monthly breakdown", 14, y);
  y += 4;
  autoTable(doc, {
    startY: y,
    head: [["Month", "Proceeds", "Profit", "Tax 30%", "TDS"]],
    body: monthly.map((m) => [
      m.month_start,
      fmtRupeeFromPaise(m.proceeds),
      fmtRupeeFromPaise(m.profit),
      fmtRupeeFromPaise(m.tax),
      fmtRupeeFromPaise(m.tds),
    ]),
    styles: { fontSize: 8 },
    headStyles: { fillColor: [66, 85, 120] },
    margin: { left: 14, right: 14 },
  });

  doc.addPage();
  doc.setFontSize(11);
  doc.text(
    `Per-match realized gains (${realized.length} rows in export)`,
    14,
    16
  );
  autoTable(doc, {
    startY: 22,
    head: [
      [
        "Asset",
        "Qty",
        "Cost",
        "Proceeds",
        "Fee",
        "Gain",
        "Tax",
        "TDS",
        "Sell date",
      ],
    ],
    body: realized.map((r) => [
      r.Asset,
      r.MatchedQtyText,
      fmtRupeeFromPaise(r.CostPaise),
      fmtRupeeFromPaise(r.ProceedsPaise),
      fmtRupeeFromPaise(r.FeePaise),
      fmtRupeeFromPaise(r.ProfitPaise),
      fmtRupeeFromPaise(r.TaxPaise),
      fmtRupeeFromPaise(r.TDSPaise),
      new Date(r.SellOccurredAt).toISOString().slice(0, 19).replace("T", " "),
    ]),
    styles: { fontSize: 7 },
    headStyles: { fillColor: [66, 85, 120] },
    margin: { left: 14, right: 14 },
    horizontalPageBreak: true,
    tableWidth: pageW - 28,
  });

  const fname = `tax-detailed-report-${yearly.year}-${yearly.basis}.pdf`;
  doc.save(fname);
}
