"use client";

import { apiJson } from "@/lib/api/client";
import { fmtINR } from "@/lib/format/inr";
import Link from "next/link";
import React, { useEffect, useState } from "react";

type Row = {
  Asset: string;
  MatchedQtyText: string;
  CostPaise: number;
  ProceedsPaise: number;
  ProfitPaise: number;
  TaxPaise: number;
  TDSPaise: number;
  SellOccurredAt: string;
};

export default function TaxRealizedPage() {
  const [items, setItems] = useState<Row[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await apiJson<{ items: Row[] }>(
          "/api/v1/tax/realized?limit=100"
        );
        if (!cancelled) setItems(res.items ?? []);
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Failed to load");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-900">
          Realized gains
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          <Link href="/tax" className="text-blue-600">
            ← Tax home
          </Link>
        </p>
      </div>

      <p className="text-xs text-amber-800 bg-amber-50 border border-amber-100 rounded-lg px-3 py-2">
        Informational only — not filing advice.
      </p>

      {error ? <p className="text-red-600">{error}</p> : null}

      <div className="overflow-x-auto rounded-xl border border-zinc-200 bg-white">
        <table className="w-full min-w-[720px] text-sm">
          <thead className="border-b bg-zinc-50 text-xs uppercase text-zinc-500">
            <tr>
              <th className="px-3 py-2 text-left">Asset</th>
              <th className="px-3 py-2 text-right">Gain</th>
              <th className="px-3 py-2 text-right">Tax</th>
              <th className="px-3 py-2 text-right">TDS</th>
              <th className="px-3 py-2 text-left">Sell</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-zinc-100">
            {(items ?? []).map((r, i) => (
              <tr key={`${r.SellOccurredAt}-${i}`}>
                <td className="px-3 py-2 font-medium">{r.Asset}</td>
                <td className="px-3 py-2 text-right">
                  ₹{fmtINR(r.ProfitPaise / 100)}
                </td>
                <td className="px-3 py-2 text-right">
                  ₹{fmtINR(r.TaxPaise / 100)}
                </td>
                <td className="px-3 py-2 text-right">
                  ₹{fmtINR(r.TDSPaise / 100)}
                </td>
                <td className="px-3 py-2 text-xs text-zinc-600">
                  {new Date(r.SellOccurredAt).toLocaleString()}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
