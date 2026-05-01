"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import type { HistoricalPricesPayload } from "@/lib/api/priceTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState, use } from "react";

function localDateISO(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

function defaultRange(days: number): { from: string; to: string } {
  const to = new Date();
  const from = new Date(to);
  from.setDate(from.getDate() - days);
  return { from: localDateISO(from), to: localDateISO(to) };
}

type HistRow = {
  timestamp: string;
  price: string;
  source: string;
};

export default function HistoricalPricePage({
  params,
}: {
  params: Promise<{ asset: string }>;
}) {
  const { asset } = use(params);
  const [from, setFrom] = useState(() => defaultRange(30).from);
  const [to, setTo] = useState(() => defaultRange(30).to);
  const [interval, setInterval] = useState("daily");
  const [rows, setRows] = useState<HistRow[] | null>(null);
  const [meta, setMeta] = useState<HistoricalPricesPayload | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        setRows(null);
        setMeta(null);
        const decoded = decodeURIComponent(asset);
        const q = new URLSearchParams({
          from,
          to,
          interval: interval || "daily",
        });
        const res = await apiJson<HistoricalPricesPayload>(
          `/api/v1/price/historical/${encodeURIComponent(decoded)}?${q.toString()}`
        );
        if (cancelled) return;
        setMeta(res);
        setRows(
          (res.items ?? []).map((p) => ({
            timestamp: p.timestamp,
            price: fmtINR(Number(p.price)),
            source: p.source ?? "—",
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
  }, [asset, from, to, interval]);

  const columns = [
    {
      header: "Timestamp",
      render: (p: HistRow) =>
        p.timestamp ? new Date(p.timestamp).toLocaleString() : "—",
    },
    { header: "Price (INR)", render: (p: HistRow) => `₹${p.price}` },
    { header: "Source", render: (p: HistRow) => p.source },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Historical Prices: {decodeURIComponent(asset)}
      </h1>
      <div className="flex flex-wrap items-end gap-3">
        <div>
          <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
            From
          </label>
          <input
            type="date"
            value={from}
            onChange={(e) => setFrom(e.target.value)}
            className="h-10 rounded-lg border border-gray-200 px-3 text-sm dark:border-gray-700 dark:bg-gray-950 dark:text-white"
          />
        </div>
        <div>
          <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
            To
          </label>
          <input
            type="date"
            value={to}
            onChange={(e) => setTo(e.target.value)}
            className="h-10 rounded-lg border border-gray-200 px-3 text-sm dark:border-gray-700 dark:bg-gray-950 dark:text-white"
          />
        </div>
        <div>
          <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
            Interval
          </label>
          <select
            value={interval}
            onChange={(e) => setInterval(e.target.value)}
            className="h-10 rounded-lg border border-gray-200 px-3 text-sm dark:border-gray-700 dark:bg-gray-950 dark:text-white"
          >
            <option value="daily">daily</option>
          </select>
        </div>
      </div>
      {meta && !loading && !error ? (
        <p className="text-xs text-gray-500 dark:text-gray-400">
          {meta.count} points · {meta.interval} · {meta.currency}
        </p>
      ) : null}
      <DataTable
        data={rows}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No historical rows (range or provider)"
      />
    </div>
  );
}
