"use client";

import { apiJson } from "@/lib/api/client";
import type { PortfolioSummaryPayload } from "@/lib/api/portfolioTypes";
import { fmtINR } from "@/lib/format/inr";
import Link from "next/link";
import React, { useEffect, useState } from "react";

type Insight = {
  id: string;
  title: string;
  description: string;
  is_read: boolean;
  created_at: string;
};

export default function DashboardPage() {
  const [portfolio, setPortfolio] = useState<PortfolioSummaryPayload | null>(
    null
  );
  const [insights, setInsights] = useState<Insight[] | null>(null);
  const [taxYear, setTaxYear] = useState<{
    total_profit: number;
    total_tax: number;
  } | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const y = new Date().getFullYear();
        const [p, ins, ty] = await Promise.all([
          apiJson<PortfolioSummaryPayload>("/api/v1/portfolio").catch(() => null),
          apiJson<Insight[]>("/api/v1/insights").catch(() => []),
          apiJson<{ total_profit: number; total_tax: number }>(
            `/api/v1/tax/summary/yearly?year=${y}&basis=fy`
          ).catch(() => null),
        ]);
        if (cancelled) return;
        setPortfolio(p);
        setInsights(Array.isArray(ins) ? ins : []);
        setTaxYear(ty);
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : "Failed to load");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const unread = (insights ?? []).filter((i) => !i.is_read).length;

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-900">Home</h1>
        <p className="mt-1 text-sm text-zinc-500">
          Portfolio snapshot, alerts, and tax hints for your account.
        </p>
      </div>

      {err ? (
        <p className="text-sm text-red-600">{err}</p>
      ) : null}

      <section className="grid gap-4 sm:grid-cols-3">
        <Link
          href="/portfolio"
          className="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm transition hover:border-blue-300"
        >
          <div className="text-xs font-medium uppercase text-zinc-500">
            Portfolio value
          </div>
          <div className="mt-1 text-xl font-semibold">
            {portfolio
              ? `₹${fmtINR(portfolio.total_value_inr)}`
              : "—"}
          </div>
          <div className="mt-1 text-xs text-zinc-500">
            P&amp;L ₹
            {portfolio ? fmtINR(portfolio.total_pnl_inr) : "—"}
          </div>
        </Link>
        <Link
          href="/tax"
          className="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm transition hover:border-blue-300"
        >
          <div className="text-xs font-medium uppercase text-zinc-500">
            Tax (FY {new Date().getFullYear()}, engine est.)
          </div>
          <div className="mt-1 text-xl font-semibold">
            {taxYear
              ? `₹${fmtINR(taxYear.total_tax / 100)}`
              : "—"}
          </div>
          <div className="mt-1 text-xs text-zinc-500">
            Profit ₹
            {taxYear ? fmtINR(taxYear.total_profit / 100) : "—"}{" "}
            — informational only
          </div>
        </Link>
        <Link
          href="/notifications"
          className="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm transition hover:border-blue-300"
        >
          <div className="text-xs font-medium uppercase text-zinc-500">
            Inbox
          </div>
          <div className="mt-1 text-xl font-semibold">{unread}</div>
          <div className="mt-1 text-xs text-zinc-500">Unread alerts</div>
        </Link>
      </section>

      <section className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
        <div className="flex items-center justify-between gap-2">
          <h2 className="font-semibold text-zinc-900">Insights</h2>
          <Link href="/portfolio/history" className="text-sm text-blue-600">
            History →
          </Link>
        </div>
        <ul className="mt-3 divide-y divide-zinc-100">
          {(insights ?? []).slice(0, 5).map((i) => (
            <li key={i.id} className="py-3">
              <p className="font-medium text-zinc-800">{i.title}</p>
              <p className="mt-1 text-sm text-zinc-600 line-clamp-2">
                {i.description}
              </p>
              {!i.is_read ? (
                <span className="mt-1 inline-block rounded bg-blue-50 px-2 py-0.5 text-xs text-blue-700">
                  New
                </span>
              ) : null}
            </li>
          ))}
          {(insights ?? []).length === 0 ? (
            <li className="py-6 text-center text-sm text-zinc-500">
              No insights yet.
            </li>
          ) : null}
        </ul>
      </section>

      <p className="text-xs text-zinc-500">
        Tax figures are estimates from the in-app engine, not filing advice.{" "}
        <Link href="/support" className="text-blue-600">
          Disclaimers
        </Link>
      </p>
    </div>
  );
}
