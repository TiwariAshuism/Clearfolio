"use client";

import { apiJson } from "@/lib/api/client";
import type { PortfolioSummaryPayload } from "@/lib/api/portfolioTypes";
import {
  wiseAlertError,
  wiseCaption,
  wiseCardSm,
  wiseLink,
  wiseSmall,
  wiseTableHead,
  wiseTableWrap,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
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
    return (
      <p className={`text-sm font-semibold ${wiseText.muted}`}>
        Loading portfolio…
      </p>
    );
  }
  if (error) {
    return <p className={wiseAlertError}>{error}</p>;
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className={wiseTitle.page}>Portfolio</h1>
          <p className={`mt-1 text-sm ${wiseText.secondary}`}>
            Holdings &amp; unrealized P&amp;L ·{" "}
            <Link href="/portfolio/history" className={wiseLink}>
              History chart
            </Link>
          </p>
        </div>
      </div>

      <div className="grid gap-3 sm:grid-cols-3">
        <div className={`${wiseCardSm} p-4`}>
          <div className={`${wiseCaption} uppercase tracking-wide`}>
            Total value
          </div>
          <div className={`mt-2 text-lg font-semibold tabular-nums ${wiseText.ink}`}>
            ₹{fmtINR(data?.total_value_inr ?? 0)}
          </div>
        </div>
        <div className={`${wiseCardSm} p-4`}>
          <div className={`${wiseCaption} uppercase tracking-wide`}>
            Invested
          </div>
          <div className={`mt-2 text-lg font-semibold tabular-nums ${wiseText.ink}`}>
            ₹{fmtINR(data?.total_invested_inr ?? 0)}
          </div>
        </div>
        <div className={`${wiseCardSm} p-4`}>
          <div className={`${wiseCaption} uppercase tracking-wide`}>
            Unrealized P&amp;L
          </div>
          <div className={`mt-2 text-lg font-semibold tabular-nums ${wiseText.ink}`}>
            ₹{fmtINR(data?.total_pnl_inr ?? 0)}
          </div>
        </div>
      </div>

      <div className={`${wiseTableWrap}`}>
        <table className="w-full min-w-[640px] text-left text-sm">
          <thead className={wiseTableHead}>
            <tr>
              <th className="px-4 py-3">Asset</th>
              <th className="px-4 py-3">Qty</th>
              <th className="px-4 py-3">Avg buy</th>
              <th className="px-4 py-3">Price</th>
              <th className="px-4 py-3">Value</th>
              <th className="px-4 py-3">P&amp;L</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[rgba(14,15,12,0.08)]">
            {(data?.assets ?? []).map((a) => (
              <tr key={a.asset}>
                <td className={`px-4 py-3 font-semibold ${wiseText.ink}`}>
                  {a.asset}
                </td>
                <td className={`px-4 py-3 ${wiseText.secondary}`}>{a.quantity}</td>
                <td className={`px-4 py-3 tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(a.avg_price_inr)}
                </td>
                <td className={`px-4 py-3 tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(a.current_price_inr)}
                </td>
                <td className={`px-4 py-3 tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(a.value_inr)}
                </td>
                <td className={`px-4 py-3 tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(a.unrealized_pnl_inr)}{" "}
                  <span className={`text-xs ${wiseText.muted}`}>
                    ({a.unrealized_pnl_pct.toFixed(1)}%)
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {(data?.assets ?? []).length === 0 ? (
          <p className={`p-6 text-center text-sm ${wiseText.muted}`}>
            No positions yet.{" "}
            <Link href="/connections" className={wiseLink}>
              Connect data
            </Link>
          </p>
        ) : null}
      </div>

      {data?.as_of ? (
        <p className={wiseSmall}>As of {data.as_of}</p>
      ) : null}
    </div>
  );
}
