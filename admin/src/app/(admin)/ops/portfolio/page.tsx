"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import type { PortfolioSummaryPayload } from "@/lib/api/portfolioTypes";
import { fmtINR } from "@/lib/format/inr";
import Link from "next/link";
import React, { useEffect, useState } from "react";

type PortfolioRow = {
  asset: string;
  quantity: string;
  avg_buy_inr: string;
  current_inr: string;
  value_inr: string;
  unrealized_inr: string;
  unrealized_pct: string;
};

export default function OpsPortfolioPage() {
  const [summary, setSummary] = useState<PortfolioSummaryPayload | null>(null);
  const [rows, setRows] = useState<PortfolioRow[] | null>(null);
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
        const res = await apiJson<PortfolioSummaryPayload>("/api/v1/portfolio");
        if (cancelled) return;
        setSummary(res);
        setRows(
          (res.assets ?? []).map((a) => ({
            asset: a.asset,
            quantity: String(a.quantity),
            avg_buy_inr: fmtINR(a.avg_price_inr),
            current_inr: fmtINR(a.current_price_inr),
            value_inr: fmtINR(a.value_inr),
            unrealized_inr: fmtINR(a.unrealized_pnl_inr),
            unrealized_pct: `${a.unrealized_pnl_pct.toFixed(1)}%`,
          }))
        );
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
    {
      header: "Asset",
      render: (a: PortfolioRow) => (
        <Link
          href={`/ops/portfolio/${encodeURIComponent(a.asset)}`}
          className="font-medium text-brand-600 hover:underline dark:text-brand-400"
        >
          {a.asset}
        </Link>
      ),
    },
    { header: "Quantity", render: (a: PortfolioRow) => a.quantity },
    { header: "Avg buy (INR)", render: (a: PortfolioRow) => a.avg_buy_inr },
    { header: "Current (INR)", render: (a: PortfolioRow) => a.current_inr },
    { header: "Value (INR)", render: (a: PortfolioRow) => a.value_inr },
    {
      header: "Unrealized P/L",
      render: (a: PortfolioRow) => (
        <span>
          {a.unrealized_inr}{" "}
          <span className="text-xs text-gray-500 dark:text-gray-400">
            ({a.unrealized_pct})
          </span>
        </span>
      ),
    },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Portfolio Overview
      </h1>
      {summary && !loading && !error ? (
        <div className="grid gap-3 rounded-xl border border-gray-200 bg-white p-4 text-sm dark:border-white/[0.05] dark:bg-white/[0.03] sm:grid-cols-3">
          <div>
            <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
              Total value
            </p>
            <p className="text-lg font-semibold text-gray-900 dark:text-white">
              ₹{fmtINR(summary.total_value_inr)}
            </p>
          </div>
          <div>
            <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
              Invested
            </p>
            <p className="text-lg font-semibold text-gray-900 dark:text-white">
              ₹{fmtINR(summary.total_invested_inr)}
            </p>
          </div>
          <div>
            <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
              Unrealized P/L
            </p>
            <p className="text-lg font-semibold text-gray-900 dark:text-white">
              ₹{fmtINR(summary.total_pnl_inr)}
            </p>
          </div>
          <p className="sm:col-span-3 text-xs text-gray-500 dark:text-gray-400">
            As of {new Date(summary.as_of).toLocaleString()}
          </p>
        </div>
      ) : null}
      <DataTable
        data={rows}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No assets in portfolio"
      />
    </div>
  );
}
