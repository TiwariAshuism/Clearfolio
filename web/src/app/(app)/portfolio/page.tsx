"use client";

import { apiJson } from "@/lib/api/client";
import type { PortfolioSummaryPayload } from "@/lib/api/portfolioTypes";
import { fmtINR } from "@/lib/format/inr";
import Link from "next/link";
import React, { useEffect, useState } from "react";

export default function PortfolioPage() {
  const [data, setData] = useState<PortfolioSummaryPayload | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await apiJson<PortfolioSummaryPayload>("/api/v1/portfolio");
        if (!cancelled) setData(res);
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Failed to load");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  if (loading) {
    return <p className="text-zinc-500">Loading portfolio…</p>;
  }
  if (error) {
    return <p className="text-red-600">{error}</p>;
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-zinc-900">Portfolio</h1>
          <p className="mt-1 text-sm text-zinc-500">
            Holdings &amp; unrealized P&amp;L ·{" "}
            <Link href="/portfolio/history" className="text-blue-600">
              History chart
            </Link>
          </p>
        </div>
      </div>

      <div className="grid gap-3 sm:grid-cols-3">
        <div className="rounded-xl border border-zinc-200 bg-white p-4">
          <div className="text-xs uppercase text-zinc-500">Total value</div>
          <div className="text-lg font-semibold">
            ₹{fmtINR(data?.total_value_inr ?? 0)}
          </div>
        </div>
        <div className="rounded-xl border border-zinc-200 bg-white p-4">
          <div className="text-xs uppercase text-zinc-500">Invested</div>
          <div className="text-lg font-semibold">
            ₹{fmtINR(data?.total_invested_inr ?? 0)}
          </div>
        </div>
        <div className="rounded-xl border border-zinc-200 bg-white p-4">
          <div className="text-xs uppercase text-zinc-500">Unrealized P&amp;L</div>
          <div className="text-lg font-semibold">
            ₹{fmtINR(data?.total_pnl_inr ?? 0)}
          </div>
        </div>
      </div>

      <div className="overflow-x-auto rounded-xl border border-zinc-200 bg-white">
        <table className="w-full min-w-[640px] text-left text-sm">
          <thead className="border-b border-zinc-200 bg-zinc-50 text-xs uppercase text-zinc-500">
            <tr>
              <th className="px-4 py-3">Asset</th>
              <th className="px-4 py-3">Qty</th>
              <th className="px-4 py-3">Avg buy</th>
              <th className="px-4 py-3">Price</th>
              <th className="px-4 py-3">Value</th>
              <th className="px-4 py-3">P&amp;L</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-zinc-100">
            {(data?.assets ?? []).map((a) => (
              <tr key={a.asset}>
                <td className="px-4 py-3 font-medium">{a.asset}</td>
                <td className="px-4 py-3">{a.quantity}</td>
                <td className="px-4 py-3">₹{fmtINR(a.avg_price_inr)}</td>
                <td className="px-4 py-3">₹{fmtINR(a.current_price_inr)}</td>
                <td className="px-4 py-3">₹{fmtINR(a.value_inr)}</td>
                <td className="px-4 py-3">
                  ₹{fmtINR(a.unrealized_pnl_inr)}{" "}
                  <span className="text-xs text-zinc-500">
                    ({a.unrealized_pnl_pct.toFixed(1)}%)
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {(data?.assets ?? []).length === 0 ? (
          <p className="p-6 text-center text-sm text-zinc-500">
            No positions yet.{" "}
            <Link href="/connections" className="text-blue-600">
              Connect data
            </Link>
          </p>
        ) : null}
      </div>

      {data?.as_of ? (
        <p className="text-xs text-zinc-400">As of {data.as_of}</p>
      ) : null}
    </div>
  );
}
