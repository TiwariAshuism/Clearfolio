"use client";

import { DataTable } from "@/components/shared/DataTable";
import Button from "@/components/ui/button/Button";
import { apiJson } from "@/lib/api/client";
import {
  buildTaxDetailedReportCsv,
  downloadTaxDetailedReportPdf,
  downloadTextFile,
} from "@/lib/export/taxDetailedReportExport";
import { fmtINR } from "@/lib/format/inr";
import Link from "next/link";
import React, { useCallback, useEffect, useMemo, useState } from "react";

function paiseStr(paise: number): string {
  return fmtINR(paise / 100);
}

/** Indian FY starting April: FY label is the calendar year of Apr 1 (e.g. Apr 2025–Mar 2026 → FY 2025). */
function defaultIndianFY(): number {
  const d = new Date();
  const y = d.getFullYear();
  const m = d.getMonth();
  return m >= 3 ? y : y - 1;
}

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

type MonthlyPayload = {
  year: number;
  basis: string;
  from: string;
  to: string;
  months: MonthlyRow[];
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
  ActualTDSPaise?: number | null;
  SellOccurredAt: string;
  BuyOccurredAt: string;
};

export default function TaxDetailedReportPage() {
  const [year, setYear] = useState(defaultIndianFY);
  const [basis, setBasis] = useState<"fy" | "calendar">("fy");
  const [yearly, setYearly] = useState<YearlyPayload | null>(null);
  const [monthly, setMonthly] = useState<MonthlyPayload | null>(null);
  const [realized, setRealized] = useState<RealizedApiRow[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [exportingPdf, setExportingPdf] = useState(false);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        const [y, m, r] = await Promise.all([
          apiJson<YearlyPayload>(
            `/api/v1/tax/summary/yearly?year=${year}&basis=${basis}`
          ),
          apiJson<MonthlyPayload>(
            `/api/v1/tax/summary/monthly?year=${year}&basis=${basis}`
          ),
          apiJson<{ items: RealizedApiRow[] }>(
            `/api/v1/tax/realized?limit=500`
          ),
        ]);
        if (!cancelled) {
          setYearly(y);
          setMonthly(m);
          setRealized(r.items ?? []);
        }
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Request failed");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [year, basis]);

  const realizedInPeriod = useMemo(() => {
    if (!realized?.length || !yearly) return realized ?? [];
    const start = new Date(yearly.from).getTime();
    const end = new Date(`${yearly.to}T23:59:59.999Z`).getTime();
    return realized.filter((r) => {
      const t = new Date(r.SellOccurredAt).getTime();
      return t >= start && t <= end;
    });
  }, [realized, yearly]);

  const exportCsv = useCallback(() => {
    if (!yearly || !monthly) return;
    const iso = new Date().toISOString();
    const months = monthly.months ?? [];
    const csv = buildTaxDetailedReportCsv(
      yearly,
      months,
      realizedInPeriod,
      iso
    );
    const fname = `tax-detailed-report-${yearly.year}-${yearly.basis}-${iso.slice(0, 10)}.csv`;
    downloadTextFile(fname, csv, "text/csv;charset=utf-8");
  }, [yearly, monthly, realizedInPeriod]);

  const exportPdf = useCallback(async () => {
    if (!yearly || !monthly) return;
    try {
      setExportingPdf(true);
      await downloadTaxDetailedReportPdf(
        yearly,
        monthly.months ?? [],
        realizedInPeriod,
        new Date().toISOString()
      );
    } finally {
      setExportingPdf(false);
    }
  }, [yearly, monthly, realizedInPeriod]);

  const canExport = Boolean(yearly && monthly && !loading);

  const monthlyColumns = useMemo(
    () => [
      {
        header: "Month",
        render: (row: MonthlyRow) => row.month_start,
      },
      {
        header: "Proceeds (₹)",
        render: (row: MonthlyRow) => paiseStr(row.proceeds),
      },
      {
        header: "Profit (₹)",
        render: (row: MonthlyRow) => paiseStr(row.profit),
      },
      {
        header: "Tax 30% (₹)",
        render: (row: MonthlyRow) => paiseStr(row.tax),
      },
      {
        header: "TDS 1% (₹)",
        render: (row: MonthlyRow) => paiseStr(row.tds),
      },
    ],
    []
  );

  const realizedColumns = useMemo(
    () => [
      { header: "Asset", render: (i: RealizedApiRow) => i.Asset },
      { header: "Qty", render: (i: RealizedApiRow) => i.MatchedQtyText },
      {
        header: "Buy cost (₹)",
        render: (i: RealizedApiRow) => paiseStr(i.CostPaise),
      },
      {
        header: "Sell proceeds (₹)",
        render: (i: RealizedApiRow) => paiseStr(i.ProceedsPaise),
      },
      {
        header: "Fee (₹)",
        render: (i: RealizedApiRow) => paiseStr(i.FeePaise),
      },
      {
        header: "Gain (₹)",
        render: (i: RealizedApiRow) => paiseStr(i.ProfitPaise),
      },
      {
        header: "Tax (₹)",
        render: (i: RealizedApiRow) => paiseStr(i.TaxPaise),
      },
      {
        header: "TDS (₹)",
        render: (i: RealizedApiRow) => paiseStr(i.TDSPaise),
      },
      {
        header: "Sell date",
        render: (i: RealizedApiRow) =>
          new Date(i.SellOccurredAt).toLocaleString(),
      },
    ],
    []
  );

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
          How tax is charged (detailed report)
        </h1>
        <p className="mt-1 text-sm text-gray-600 dark:text-gray-400">
          Line-by-line breakdown for the selected user (respects{" "}
          <strong>X-Act-As-User</strong> when set). Amounts are from the tax
          engine; this is not legal advice.
        </p>
      </div>

      <section className="rounded-xl border border-gray-200 bg-white p-5 dark:border-white/[0.08] dark:bg-white/[0.03]">
        <h2 className="text-sm font-semibold text-gray-900 dark:text-white">
          Rules used in this product (India VDA — MVP)
        </h2>
        <ul className="mt-3 list-disc space-y-2 pl-5 text-sm text-gray-700 dark:text-gray-300">
          <li>
            <strong>FIFO matching:</strong> Each eligible{" "}
            <strong>SELL</strong> is matched against earlier{" "}
            <strong>BUY</strong> lots (per asset and source bucket).{" "}
            <strong>BUY</strong> fees increase cost basis;{" "}
            <strong>SELL</strong> fees can reduce taxable profit when enabled.
          </li>
          <li>
            <strong>Section 115BBH-style gain tax:</strong> On each matched lot,{" "}
            <strong>profit = proceeds − cost − applicable sell fee</strong>.
            Tax is <strong>30% of positive profit only</strong>; losses on a
            match do not reduce tax on other matches in this MVP.
          </li>
          <li>
            <strong>TDS (194S policy in engine):</strong> On each taxable{" "}
            <strong>SELL</strong>, TDS may apply as{" "}
            <strong>1% of sell proceeds</strong> once cumulative FY proceeds
            cross a threshold (default engine: higher threshold for
            &quot;specified&quot; buyers, lower for others — see tax-service{" "}
            <code className="text-xs">DefaultTDSPolicy</code>). TDS is allocated
            across FIFO matches proportionally to proceeds on that sell.
          </li>
          <li>
            <strong>Income events</strong> (airdrops, staking, mining rewards)
            are tracked separately; see{" "}
            <Link
              href="/ops/tax-summary/income-events"
              className="text-brand-600 hover:underline dark:text-brand-400"
            >
              Income events
            </Link>
            .
          </li>
        </ul>
        <p className="mt-3 text-xs text-gray-500 dark:text-gray-400">
          Full filing-style rows:{" "}
          <Link
            href="/ops/tax-summary/schedule-vda"
            className="text-brand-600 hover:underline dark:text-brand-400"
          >
            Schedule VDA
          </Link>
          . Raw ledger-derived rows:{" "}
          <Link
            href="/ops/tax-summary/raw-records"
            className="text-brand-600 hover:underline dark:text-brand-400"
          >
            Raw records
          </Link>
          .
        </p>
      </section>

      <div className="flex flex-wrap items-end gap-3">
        <div>
          <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
            Year
          </label>
          <input
            type="number"
            min={2000}
            max={2100}
            value={year}
            onChange={(e) => setYear(Number(e.target.value))}
            className="h-10 w-28 rounded-lg border border-gray-200 bg-white px-3 text-sm text-gray-900 dark:border-gray-700 dark:bg-gray-950 dark:text-white"
          />
        </div>
        <div>
          <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
            Basis
          </label>
          <select
            value={basis}
            onChange={(e) =>
              setBasis(e.target.value === "calendar" ? "calendar" : "fy")
            }
            className="h-10 rounded-lg border border-gray-200 bg-white px-3 text-sm text-gray-900 dark:border-gray-700 dark:bg-gray-950 dark:text-white"
          >
            <option value="fy">Financial year (Apr–Mar)</option>
            <option value="calendar">Calendar year</option>
          </select>
        </div>
        <div className="flex flex-wrap gap-2 pb-0.5">
          <Button
            size="sm"
            variant="outline"
            type="button"
            disabled={!canExport}
            onClick={exportCsv}
          >
            Export CSV
          </Button>
          <Button
            size="sm"
            variant="outline"
            type="button"
            disabled={!canExport || exportingPdf}
            onClick={() => void exportPdf()}
          >
            {exportingPdf ? "Building PDF…" : "Export PDF"}
          </Button>
        </div>
      </div>
      <p className="text-xs text-gray-500 dark:text-gray-400">
        CSV uses INR paise integers for amounts (same as API). PDF is a readable
        summary document for the selected period and current act-as user.
      </p>

      {error ? (
        <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
      ) : null}

      {loading && !yearly ? (
        <p className="text-sm text-gray-500">Loading…</p>
      ) : yearly ? (
        <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div className="rounded-lg border border-gray-200 bg-gray-50 p-4 dark:border-white/[0.08] dark:bg-white/[0.05]">
            <div className="text-xs uppercase text-gray-500 dark:text-gray-400">
              Sell proceeds
            </div>
            <div className="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
              ₹{paiseStr(yearly.total_proceeds)}
            </div>
          </div>
          <div className="rounded-lg border border-gray-200 bg-gray-50 p-4 dark:border-white/[0.08] dark:bg-white/[0.05]">
            <div className="text-xs uppercase text-gray-500 dark:text-gray-400">
              Realized profit (FIFO)
            </div>
            <div className="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
              ₹{paiseStr(yearly.total_profit)}
            </div>
          </div>
          <div className="rounded-lg border border-gray-200 bg-gray-50 p-4 dark:border-white/[0.08] dark:bg-white/[0.05]">
            <div className="text-xs uppercase text-gray-500 dark:text-gray-400">
              Tax on gains (30%)
            </div>
            <div className="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
              ₹{paiseStr(yearly.total_tax)}
            </div>
          </div>
          <div className="rounded-lg border border-gray-200 bg-gray-50 p-4 dark:border-white/[0.08] dark:bg-white/[0.05]">
            <div className="text-xs uppercase text-gray-500 dark:text-gray-400">
              TDS on sells (engine)
            </div>
            <div className="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
              ₹{paiseStr(yearly.total_tds)}
            </div>
          </div>
        </section>
      ) : null}

      {yearly ? (
        <p className="text-xs text-gray-500 dark:text-gray-400">
          Period: {yearly.from} → {yearly.to} · {yearly.currency}
        </p>
      ) : null}

      <section className="space-y-2">
        <h2 className="text-sm font-semibold text-gray-900 dark:text-white">
          Monthly breakdown
        </h2>
        <DataTable
          data={monthly?.months ?? null}
          columns={monthlyColumns}
          loading={loading}
          error={null}
        />
      </section>

      <section className="space-y-2">
        <h2 className="text-sm font-semibold text-gray-900 dark:text-white">
          Per-match realized gains (tax &amp; TDS per FIFO row)
        </h2>
        <p className="text-xs text-gray-500 dark:text-gray-400">
          Showing {realizedInPeriod.length} FIFO rows with sell date in the
          selected period (loaded up to 500 most recent matches; older rows may
          be missing here). Tax column is 30% of positive profit on that row;
          TDS is allocated from the parent sell.
        </p>
        <DataTable
          data={realizedInPeriod}
          columns={realizedColumns}
          loading={loading}
          error={null}
        />
      </section>
    </div>
  );
}
