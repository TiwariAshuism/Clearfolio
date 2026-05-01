"use client";

import { apiJson } from "@/lib/api/client";
import {
  wiseBtnSecondary,
  wiseLink,
  wiseSmall,
  wiseTableHead,
  wiseTableWrap,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
import { fmtINR } from "@/lib/format/inr";
import dynamic from "next/dynamic";
import type { ApexOptions } from "apexcharts";
import Link from "next/link";
import React, { useEffect, useMemo, useState } from "react";

const Chart = dynamic(() => import("react-apexcharts"), { ssr: false });

type HistoryPoint = {
  timestamp: string;
  total_value_inr: number;
  total_invested_inr: number;
  total_pnl_inr: number;
};

export default function PortfolioHistoryPage() {
  const [rows, setRows] = useState<HistoryPoint[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const load = React.useCallback(async () => {
    setError(null);
    setLoading(true);
    try {
      await apiJson("/api/v1/portfolio").catch(() => {
        /* snapshot may still seed when portfolio loads; ignore errors here */
      });
      const res = await apiJson<HistoryPoint[]>("/api/v1/portfolio/history");
      setRows(Array.isArray(res) ? res : []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    const onVis = () => {
      if (document.visibilityState === "visible") void load();
    };
    document.addEventListener("visibilitychange", onVis);
    return () => document.removeEventListener("visibilitychange", onVis);
  }, [load]);

  const series = useMemo(() => {
    const pts = rows ?? [];
    const asc = [...pts].sort(
      (a, b) =>
        new Date(a.timestamp).getTime() - new Date(b.timestamp).getTime()
    );
    return [
      {
        name: "Value (₹)",
        data: asc.map((r) => ({
          x: new Date(r.timestamp).getTime(),
          y: r.total_value_inr,
        })),
      },
      {
        name: "Invested (₹)",
        data: asc.map((r) => ({
          x: new Date(r.timestamp).getTime(),
          y: r.total_invested_inr,
        })),
      },
    ];
  }, [rows]);

  const chartKey = useMemo(() => {
    const pts = rows ?? [];
    if (pts.length === 0) return "empty";
    let newest = pts[0]!.timestamp;
    for (const p of pts) {
      if (new Date(p.timestamp) > new Date(newest)) newest = p.timestamp;
    }
    return `${pts.length}-${newest}`;
  }, [rows]);

  const options: ApexOptions = useMemo(
    () => ({
      chart: {
        toolbar: { show: false },
        zoom: { enabled: false },
        fontFamily: "inherit",
      },
      stroke: { curve: "smooth", width: 2 },
      xaxis: { type: "datetime" },
      yaxis: {
        labels: {
          formatter: (v: number) => `₹${fmtINR(v)}`,
        },
      },
      legend: { position: "top" },
      colors: ["#163300", "#9fe870"],
      grid: { borderColor: "rgba(14,15,12,0.12)" },
    }),
    []
  );

  return (
    <div className="space-y-6">
      <div>
        <h1 className={wiseTitle.page}>Portfolio history</h1>
        <div className="mt-1 flex flex-wrap items-center gap-3 text-sm">
          <Link href="/portfolio" className={wiseLink}>
            ← Holdings
          </Link>
          <button
            type="button"
            disabled={loading}
            onClick={() => void load()}
            className={`${wiseBtnSecondary} py-1.5 text-xs`}
          >
            {loading ? "Refreshing…" : "Refresh chart"}
          </button>
        </div>
      </div>

      <p className={`text-xs ${wiseText.muted}`}>
        New points are recorded when portfolio totals are computed (this page
        loads them first), at most once per{" "}
        <span className={wiseText.secondary}>SNAPSHOT_INTERVAL</span> on the
        server (default 5 minutes). Use Refresh if you just waited past that
        window.
      </p>

      {error ? (
        <p className={`text-sm font-semibold ${wiseText.danger}`}>{error}</p>
      ) : null}

      {rows && rows.length > 0 ? (
        <div className="rounded-[20px] border border-[rgba(14,15,12,0.12)] bg-white p-4 shadow-[rgba(14,15,12,0.12)_0px_0px_0px_1px]">
          <Chart
            key={chartKey}
            options={options}
            series={series}
            type="area"
            height={320}
          />
        </div>
      ) : !error && !loading ? (
        <p className={`text-sm ${wiseText.muted}`}>No history points yet.</p>
      ) : null}

      <div className={wiseTableWrap}>
        <table className="w-full min-w-[520px] text-left text-sm">
          <thead className={wiseTableHead}>
            <tr>
              <th className="px-4 py-2">Time</th>
              <th className="px-4 py-2">Value</th>
              <th className="px-4 py-2">P&amp;L</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[rgba(14,15,12,0.08)]">
            {(rows ?? []).slice(0, 30).map((r, i) => (
              <tr key={`${r.timestamp}-${i}`}>
                <td className={`px-4 py-2 ${wiseText.secondary}`}>
                  {new Date(r.timestamp).toLocaleString()}
                </td>
                <td className={`px-4 py-2 tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(r.total_value_inr)}
                </td>
                <td className={`px-4 py-2 tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(r.total_pnl_inr)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <p className={wiseSmall}>
        Chart uses brand greens for value vs invested — verify against raw rows.
      </p>
    </div>
  );
}
