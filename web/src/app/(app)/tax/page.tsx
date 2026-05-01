"use client";

import { apiJson } from "@/lib/api/client";
import {
  wiseAlertWarn,
  wiseBtnSecondary,
  wiseCaption,
  wiseCardSm,
  wiseInput,
  wiseLabel,
  wiseSmall,
  wiseTableHead,
  wiseTableWrap,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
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
        <h1 className={wiseTitle.page}>Personal tax center</h1>
        <p className={`mt-3 ${wiseAlertWarn}`}>
          <strong className={wiseText.ink}>Disclaimer:</strong> Figures come from
          this app&apos;s tax engine only. They are not legal, accounting, or
          filing advice. Consult a qualified professional before relying on them
          for compliance.
        </p>
      </div>

      <div className="flex flex-wrap gap-3">
        <div>
          <label className={wiseLabel} htmlFor="tax-fy">
            Financial year (starts April)
          </label>
          <input
            id="tax-fy"
            type="number"
            value={fy}
            onChange={(e) => setFy(Number(e.target.value))}
            className={`${wiseInput} w-28`}
          />
        </div>
        <div className="flex flex-wrap items-end gap-2">
          <Link href="/tax/realized" className={`${wiseBtnSecondary} py-2 text-sm`}>
            Realized gains
          </Link>
          <Link
            href="/tax/schedule-vda"
            className={`${wiseBtnSecondary} py-2 text-sm`}
          >
            Schedule VDA export
          </Link>
        </div>
      </div>

      {error ? (
        <p className={`text-sm font-semibold ${wiseText.danger}`}>{error}</p>
      ) : null}

      {yearly ? (
        <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {(
            [
              ["Proceeds", yearly.total_proceeds],
              ["Profit", yearly.total_profit],
              ["Tax (30%)", yearly.total_tax],
              ["TDS", yearly.total_tds],
            ] as const
          ).map(([label, cents]) => (
            <div key={label} className={`${wiseCardSm} p-4`}>
              <div className={`${wiseCaption} uppercase tracking-wide`}>
                {label}
              </div>
              <div className={`mt-2 text-lg font-semibold tabular-nums ${wiseText.ink}`}>
                ₹{fmtINR(cents / 100)}
              </div>
            </div>
          ))}
        </section>
      ) : null}

      {yearly ? (
        <p className={wiseSmall}>
          Period {yearly.from} → {yearly.to} · Amounts in INR (from paise in API).
        </p>
      ) : null}

      <section>
        <h2 className={`mb-3 font-semibold tracking-tight ${wiseText.ink}`}>
          Monthly
        </h2>
        <div className={wiseTableWrap}>
          <table className="w-full min-w-[480px] text-sm">
            <thead className={wiseTableHead}>
              <tr>
                <th className="px-3 py-2 text-left">Month</th>
                <th className="px-3 py-2 text-right">Tax</th>
                <th className="px-3 py-2 text-right">TDS</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[rgba(14,15,12,0.08)]">
              {(monthly?.months ?? []).map((row) => (
                <tr key={row.month_start}>
                  <td className={`px-3 py-2 ${wiseText.secondary}`}>
                    {row.month_start}
                  </td>
                  <td className={`px-3 py-2 text-right tabular-nums ${wiseText.secondary}`}>
                    ₹{fmtINR(row.tax / 100)}
                  </td>
                  <td className={`px-3 py-2 text-right tabular-nums ${wiseText.secondary}`}>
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
