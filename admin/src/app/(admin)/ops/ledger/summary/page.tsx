"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import type { BooksSummaryResponsePayload } from "@/lib/api/booksTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState } from "react";

type CategoryRow = {
  category: string;
  inflows: string;
  outflows: string;
  net: string;
  count: string;
};

export default function BooksSummaryPage() {
  const [summary, setSummary] = useState<BooksSummaryResponsePayload | null>(
    null
  );
  const [rows, setRows] = useState<CategoryRow[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        setSummary(null);
        setRows(null);
        const res = await apiJson<BooksSummaryResponsePayload>(
          "/api/v1/books/summary"
        );
        if (cancelled) return;
        setSummary(res);
        const mapped = Object.entries(res.categories ?? {})
          .sort(([a], [b]) => a.localeCompare(b))
          .map(([category, t]) => ({
            category,
            inflows: fmtINR(Number(t.inflows_in_inr)),
            outflows: fmtINR(Number(t.outflows_in_inr)),
            net: fmtINR(Number(t.net_in_inr)),
            count: String(t.count ?? 0),
          }));
        setRows(mapped);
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
  }, []);

  const columns = [
    { header: "Category", render: (r: CategoryRow) => r.category },
    { header: "Inflows (INR)", render: (r: CategoryRow) => `₹${r.inflows}` },
    { header: "Outflows (INR)", render: (r: CategoryRow) => `₹${r.outflows}` },
    { header: "Net (INR)", render: (r: CategoryRow) => `₹${r.net}` },
    { header: "Entries", render: (r: CategoryRow) => r.count },
  ];

  const cards = summary?.cards;

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Books Summary
      </h1>
      {summary && !loading && !error ? (
        <div className="space-y-2 rounded-xl border border-gray-200 bg-white p-4 text-sm dark:border-white/[0.05] dark:bg-white/[0.03]">
          <p className="text-xs text-gray-500 dark:text-gray-400">
            {summary.derived_from} · {summary.currency} · bucket{" "}
            <code className="text-[11px]">{summary.bucket}</code>
            {summary.summary_version
              ? ` · ${summary.summary_version}`
              : null}
          </p>
          {summary.from && summary.to ? (
            <p className="text-xs text-gray-500 dark:text-gray-400">
              Range: {summary.from} → {summary.to}
            </p>
          ) : null}
          {cards ? (
            <div className="grid gap-2 border-t border-gray-100 pt-3 dark:border-white/[0.06] sm:grid-cols-2 lg:grid-cols-3">
              <Metric label="Cash in" value={cards.cash_in_in_inr} />
              <Metric label="Cash out" value={cards.cash_out_in_inr} />
              <Metric label="Fees paid" value={cards.fees_paid_in_inr} />
              <Metric label="Reward income" value={cards.reward_income_in_inr} />
              <Metric
                label="Internal xfer in"
                value={cards.internal_transfers_in_inr}
              />
              <Metric
                label="Internal xfer out"
                value={cards.internal_transfers_out_in_inr}
              />
              <Metric label="Net cash" value={cards.net_cash_in_inr} />
              <Metric
                label="Net realized cash"
                value={cards.net_realized_cash_in_inr}
              />
              <Metric
                label="Realized profit (cash proxy)"
                value={cards.realized_profit_in_inr}
              />
            </div>
          ) : null}
        </div>
      ) : null}
      <DataTable
        data={rows}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No category totals (empty ledger or filters)"
      />
    </div>
  );
}

function Metric({ label, value }: { label: string; value: number }) {
  return (
    <div>
      <p className="text-[11px] uppercase text-gray-500 dark:text-gray-400">
        {label}
      </p>
      <p className="font-medium text-gray-900 dark:text-white">
        ₹{fmtINR(Number(value))}
      </p>
    </div>
  );
}
