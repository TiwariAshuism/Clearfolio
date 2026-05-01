"use client";

import { apiJson } from "@/lib/api/client";
import { fmtINR } from "@/lib/format/inr";
import Link from "next/link";
import React, { useEffect, useState } from "react";

function defaultFY(): number {
  const d = new Date();
  const y = d.getFullYear();
  const m = d.getMonth();
  return m >= 3 ? y : y - 1;
}

type MonthlyPayload = {
  months: Array<{
    month_start: string;
    proceeds: number;
    profit: number;
    tax: number;
    tds: number;
  }>;
};

export default function TaxHomePage() {
  const [fy, setFy] = useState(defaultFY);
  const [yearly, setYearly] = useState<{
    total_proceeds: number;
    total_profit: number;
    total_tax: number;
    total_tds: number;
    from: string;
    to: string;
  } | null>(null);
  const [monthly, setMonthly] = useState<MonthlyPayload | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [y, m] = await Promise.all([
          apiJson<{
            total_proceeds: number;
            total_profit: number;
            total_tax: number;
            total_tds: number;
            from: string;
            to: string;
          }>(`/api/v1/tax/summary/yearly?year=${fy}&basis=fy`),
          apiJson<MonthlyPayload>(
            `/api/v1/tax/summary/monthly?year=${fy}&basis=fy`
          ),
        ]);
        if (cancelled) return;
        setYearly(y);
        setMonthly(m);
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Failed to load tax");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [fy]);

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-900">
          Personal tax center
        </h1>
        <p className="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900 border border-amber-100">
          <strong>Disclaimer:</strong> Figures come from this app&apos;s tax engine only.
          They are not legal, accounting, or filing advice. Consult a qualified
          professional before relying on them for compliance.
        </p>
      </div>

      <div className="flex flex-wrap gap-3">
        <div>
          <label className="mb-1 block text-xs text-zinc-500">
            Financial year (starts April)
          </label>
          <input
            type="number"
            value={fy}
            onChange={(e) => setFy(Number(e.target.value))}
            className="w-28 rounded-lg border border-zinc-200 px-3 py-2 text-sm"
          />
        </div>
        <div className="flex flex-wrap items-end gap-2">
          <Link
            href="/tax/realized"
            className="rounded-lg bg-zinc-100 px-4 py-2 text-sm font-medium text-zinc-800 hover:bg-zinc-200"
          >
            Realized gains
          </Link>
          <Link
            href="/tax/schedule-vda"
            className="rounded-lg bg-zinc-100 px-4 py-2 text-sm font-medium text-zinc-800 hover:bg-zinc-200"
          >
            Schedule VDA export
          </Link>
        </div>
      </div>

      {error ? <p className="text-sm text-red-600">{error}</p> : null}

      {yearly ? (
        <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div className="rounded-xl border border-zinc-200 bg-white p-4">
            <div className="text-xs uppercase text-zinc-500">Proceeds</div>
            <div className="text-lg font-semibold">
              ₹{fmtINR(yearly.total_proceeds / 100)}
            </div>
          </div>
          <div className="rounded-xl border border-zinc-200 bg-white p-4">
            <div className="text-xs uppercase text-zinc-500">Profit</div>
            <div className="text-lg font-semibold">
              ₹{fmtINR(yearly.total_profit / 100)}
            </div>
          </div>
          <div className="rounded-xl border border-zinc-200 bg-white p-4">
            <div className="text-xs uppercase text-zinc-500">Tax (30%)</div>
            <div className="text-lg font-semibold">
              ₹{fmtINR(yearly.total_tax / 100)}
            </div>
          </div>
          <div className="rounded-xl border border-zinc-200 bg-white p-4">
            <div className="text-xs uppercase text-zinc-500">TDS</div>
            <div className="text-lg font-semibold">
              ₹{fmtINR(yearly.total_tds / 100)}
            </div>
          </div>
        </section>
      ) : null}

      {yearly ? (
        <p className="text-xs text-zinc-400">
          Period {yearly.from} → {yearly.to} · Amounts in INR (from paise in API).
        </p>
      ) : null}

      <section>
        <h2 className="mb-2 font-semibold text-zinc-900">Monthly</h2>
        <div className="overflow-x-auto rounded-xl border border-zinc-200 bg-white">
          <table className="w-full min-w-[480px] text-sm">
            <thead className="border-b bg-zinc-50 text-xs uppercase text-zinc-500">
              <tr>
                <th className="px-3 py-2 text-left">Month</th>
                <th className="px-3 py-2 text-right">Tax</th>
                <th className="px-3 py-2 text-right">TDS</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100">
              {(monthly?.months ?? []).map((row) => (
                <tr key={row.month_start}>
                  <td className="px-3 py-2">{row.month_start}</td>
                  <td className="px-3 py-2 text-right">
                    ₹{fmtINR(row.tax / 100)}
                  </td>
                  <td className="px-3 py-2 text-right">
                    ₹{fmtINR(row.tds / 100)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
