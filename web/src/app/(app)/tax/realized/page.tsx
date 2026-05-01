"use client";

import { apiJson } from "@/lib/api/client";
import {
  wiseAlertWarn,
  wiseLink,
  wiseTableHead,
  wiseTableWrap,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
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
        <h1 className={wiseTitle.page}>Realized gains</h1>
        <p className={`mt-1 text-sm ${wiseText.secondary}`}>
          <Link href="/tax" className={wiseLink}>
            ← Tax home
          </Link>
        </p>
      </div>

      <p className={`text-xs ${wiseAlertWarn}`}>
        Informational only — not filing advice.
      </p>

      {error ? (
        <p className={`font-semibold ${wiseText.danger}`}>{error}</p>
      ) : null}

      <div className={wiseTableWrap}>
        <table className="w-full min-w-[720px] text-sm">
          <thead className={wiseTableHead}>
            <tr>
              <th className="px-3 py-2 text-left">Asset</th>
              <th className="px-3 py-2 text-right">Gain</th>
              <th className="px-3 py-2 text-right">Tax</th>
              <th className="px-3 py-2 text-right">TDS</th>
              <th className="px-3 py-2 text-left">Sell</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[rgba(14,15,12,0.08)]">
            {(items ?? []).map((r, i) => (
              <tr key={`${r.SellOccurredAt}-${i}`}>
                <td className={`px-3 py-2 font-semibold ${wiseText.ink}`}>
                  {r.Asset}
                </td>
                <td className={`px-3 py-2 text-right tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(r.ProfitPaise / 100)}
                </td>
                <td className={`px-3 py-2 text-right tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(r.TaxPaise / 100)}
                </td>
                <td className={`px-3 py-2 text-right tabular-nums ${wiseText.secondary}`}>
                  ₹{fmtINR(r.TDSPaise / 100)}
                </td>
                <td className={`px-3 py-2 text-xs ${wiseText.secondary}`}>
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
