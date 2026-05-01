"use client";

import { apiJson } from "@/lib/api/client";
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

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await apiJson<HistoryPoint[]>("/api/v1/portfolio/history");
        if (!cancelled) setRows(Array.isArray(res) ? res : []);
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Failed to load");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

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
      colors: ["#2563eb", "#94a3b8"],
      grid: { borderColor: "#e4e4e7" },
    }),
    []
  );

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-900">
          Portfolio history
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          <Link href="/portfolio" className="text-blue-600">
            ← Holdings
          </Link>
        </p>
      </div>

      {error ? <p className="text-sm text-red-600">{error}</p> : null}

      {rows && rows.length > 0 ? (
        <div className="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm">
          <Chart options={options} series={series} type="area" height={320} />
        </div>
      ) : !error ? (
        <p className="text-sm text-zinc-500">No history points yet.</p>
      ) : null}

      <div className="overflow-x-auto rounded-xl border border-zinc-200 bg-white">
        <table className="w-full min-w-[520px] text-left text-sm">
          <thead className="border-b bg-zinc-50 text-xs uppercase text-zinc-500">
            <tr>
              <th className="px-4 py-2">Time</th>
              <th className="px-4 py-2">Value</th>
              <th className="px-4 py-2">P&amp;L</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-zinc-100">
            {(rows ?? []).slice(0, 30).map((r, i) => (
              <tr key={`${r.timestamp}-${i}`}>
                <td className="px-4 py-2">
                  {new Date(r.timestamp).toLocaleString()}
                </td>
                <td className="px-4 py-2">₹{fmtINR(r.total_value_inr)}</td>
                <td className="px-4 py-2">₹{fmtINR(r.total_pnl_inr)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
