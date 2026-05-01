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

  const statCard =
    "group relative overflow-hidden rounded-2xl border border-zinc-200/90 bg-white p-5 shadow-[0_12px_40px_-28px_rgba(15,23,42,0.35)] ring-1 ring-black/[0.03] transition hover:border-blue-300/80 hover:shadow-[0_18px_50px_-28px_rgba(37,99,235,0.35)]";

  return (
    <div className="space-y-8 md:space-y-10">
      <div className="relative overflow-hidden rounded-2xl border border-zinc-200/90 bg-gradient-to-br from-white via-white to-blue-50/60 p-6 shadow-[0_12px_40px_-28px_rgba(15,23,42,0.2)] ring-1 ring-black/[0.04] md:p-8">
        <div className="absolute -right-16 -top-16 h-40 w-40 rounded-full bg-blue-500/10 blur-3xl" aria-hidden />
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900 md:text-3xl">
          Home
        </h1>
        <p className="mt-2 max-w-xl text-sm leading-relaxed text-zinc-600 md:text-base">
          Portfolio snapshot, alerts, and tax hints — pick up where you left off.
        </p>
      </div>

      {err ? (
        <div className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
          {err}
        </div>
      ) : null}

      <section className="grid gap-4 sm:grid-cols-3">
        <Link href="/portfolio" className={statCard}>
          <div className="text-[11px] font-semibold uppercase tracking-wide text-zinc-500">
            Portfolio value
          </div>
          <div className="mt-2 text-2xl font-semibold tracking-tight text-zinc-900 tabular-nums">
            {portfolio
              ? `₹${fmtINR(portfolio.total_value_inr)}`
              : "—"}
          </div>
          <div className="mt-2 text-xs font-medium text-zinc-500">
            P&amp;L ₹
            <span className="tabular-nums text-zinc-700">
              {portfolio ? fmtINR(portfolio.total_pnl_inr) : "—"}
            </span>
          </div>
        </Link>
        <Link href="/tax" className={statCard}>
          <div className="text-[11px] font-semibold uppercase tracking-wide text-zinc-500">
            Tax (FY {new Date().getFullYear()}, est.)
          </div>
          <div className="mt-2 text-2xl font-semibold tracking-tight text-zinc-900 tabular-nums">
            {taxYear
              ? `₹${fmtINR(taxYear.total_tax / 100)}`
              : "—"}
          </div>
          <div className="mt-2 text-xs text-zinc-500">
            Profit ₹
            <span className="tabular-nums font-medium text-zinc-700">
              {taxYear ? fmtINR(taxYear.total_profit / 100) : "—"}
            </span>
            <span className="mt-1 block text-[11px] font-normal text-zinc-400">
              Informational only
            </span>
          </div>
        </Link>
        <Link href="/notifications" className={statCard}>
          <div className="text-[11px] font-semibold uppercase tracking-wide text-zinc-500">
            Inbox
          </div>
          <div className="mt-2 text-2xl font-semibold tracking-tight text-zinc-900 tabular-nums">
            {unread}
          </div>
          <div className="mt-2 text-xs font-medium text-zinc-500">
            Unread alerts
          </div>
        </Link>
      </section>

      <section className="rounded-2xl border border-zinc-200/90 bg-white p-5 shadow-[0_12px_40px_-28px_rgba(15,23,42,0.2)] ring-1 ring-black/[0.03] md:p-6">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-100 pb-4">
          <h2 className="text-lg font-semibold tracking-tight text-zinc-900">
            Insights
          </h2>
          <Link
            href="/portfolio/history"
            className="text-sm font-medium text-blue-600 underline-offset-4 hover:text-blue-700 hover:underline"
          >
            Trade history
          </Link>
        </div>
        <ul className="divide-y divide-zinc-100">
          {(insights ?? []).slice(0, 5).map((i) => (
            <li key={i.id} className="py-4 first:pt-3">
              <p className="font-medium text-zinc-900">{i.title}</p>
              <p className="mt-1 text-sm leading-relaxed text-zinc-600 line-clamp-2">
                {i.description}
              </p>
              {!i.is_read ? (
                <span className="mt-2 inline-block rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-semibold text-blue-700 ring-1 ring-blue-100">
                  New
                </span>
              ) : null}
            </li>
          ))}
          {(insights ?? []).length === 0 ? (
            <li className="py-10 text-center text-sm text-zinc-500">
              No insights yet.
            </li>
          ) : null}
        </ul>
      </section>

      <p className="text-xs leading-relaxed text-zinc-500">
        Tax figures are estimates from the in-app engine, not filing advice.{" "}
        <Link href="/support" className="text-blue-600">
          Disclaimers
        </Link>
      </p>
    </div>
  );
}
