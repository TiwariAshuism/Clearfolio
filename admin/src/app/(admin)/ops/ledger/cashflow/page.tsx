"use client";

import { apiJson } from "@/lib/api/client";
import type { LedgerCashflowPayload } from "@/lib/api/booksTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState } from "react";

export default function CashflowPage() {
  const [data, setData] = useState<LedgerCashflowPayload | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        setData(null);
        const res = await apiJson<LedgerCashflowPayload>(
          "/api/v1/ledger/cashflow"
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
  }, []);

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Cashflow
      </h1>
      <p className="text-xs text-gray-500 dark:text-gray-400">
        Aggregate ledger cashflow (INR). Optional query{" "}
        <code className="text-[11px]">from</code> /{" "}
        <code className="text-[11px]">to</code> (RFC3339) scopes the window.
      </p>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p className="text-sm text-gray-500">Loading…</p>
        ) : error ? (
          <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
        ) : data ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Metric label="Inflow" value={data.inflow_in_inr} />
            <Metric label="Outflow" value={data.outflow_in_inr} />
            <Metric label="Fees" value={data.fee_in_inr} />
            <Metric label="Net" value={data.net_in_inr} emphasize />
          </div>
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
