"use client";

import { apiJson } from "@/lib/api/client";
import type { LedgerDailySummaryPayload } from "@/lib/api/booksTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState } from "react";

function localDateISO(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

export default function DailySummaryPage() {
  const [day, setDay] = useState<string>(() => localDateISO(new Date()));
  const [data, setData] = useState<LedgerDailySummaryPayload | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        setData(null);
        const q = new URLSearchParams({ day });
        const res = await apiJson<LedgerDailySummaryPayload>(
          `/api/v1/ledger/daily?${q.toString()}`
        );
        if (!cancelled) setData(res);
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
  }, [day]);

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Daily Summary
      </h1>
      <div className="flex flex-wrap items-end gap-3">
        <div>
          <label
            htmlFor="ledger-day"
            className="mb-1 block text-xs text-gray-600 dark:text-gray-400"
          >
            Day (YYYY-MM-DD)
          </label>
          <input
            id="ledger-day"
            type="date"
            value={day}
            onChange={(e) => setDay(e.target.value)}
            className="h-10 rounded-lg border border-gray-200 px-3 text-sm dark:border-gray-700 dark:bg-gray-950 dark:text-white"
          />
        </div>
      </div>
      <p className="text-xs text-gray-500 dark:text-gray-400">
        Matches ledger API{" "}
        <code className="text-[11px]">GET /api/v1/ledger/daily?day=…</code>.
      </p>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p className="text-sm text-gray-500">Loading…</p>
        ) : error ? (
          <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
        ) : data ? (
          <>
            <p className="mb-4 text-sm text-gray-600 dark:text-gray-300">
              Day:{" "}
              <span className="font-medium text-gray-900 dark:text-white">
                {data.day}
              </span>
            </p>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              <Metric label="Inflow" value={data.inflow_in_inr} />
              <Metric label="Outflow" value={data.outflow_in_inr} />
              <Metric label="Fees" value={data.fee_in_inr} />
              <Metric label="Net" value={data.net_in_inr} emphasize />
            </div>
          </>
        ) : null}
      </div>
    </div>
  );
}

function Metric({
  label,
  value,
  emphasize,
}: {
  label: string;
  value: number;
  emphasize?: boolean;
}) {
  const n = Number(value);
  const formatted = Number.isFinite(n) ? fmtINR(n) : "—";
  return (
    <div>
      <p className="text-[11px] uppercase text-gray-500 dark:text-gray-400">
        {label}
      </p>
      <p
        className={`text-lg font-semibold tabular-nums ${
          emphasize
            ? "text-gray-900 dark:text-white"
            : "text-gray-800 dark:text-gray-100"
        }`}
      >
        ₹{formatted}
      </p>
    </div>
  );
}
