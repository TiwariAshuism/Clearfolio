"use client";

import { apiJson } from "@/lib/api/client";
import type { PortfolioSummaryPayload } from "@/lib/api/portfolioTypes";
import {
  wiseAlertError,
  wiseBodyMuted,
  wiseCaption,
  wiseCardSm,
  wiseLink,
  wisePage,
  wisePageIntro,
  wiseSmall,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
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

const statCard =
  `${wiseCardSm} block p-5 transition-transform duration-150 hover:scale-[1.02] hover:border-[rgba(159,232,112,0.45)]`;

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
    <div className={wisePage}>
      <div className={wisePageIntro}>
        <h1 className={wiseTitle.page}>Home</h1>
        <p className={`mt-2 max-w-xl ${wiseBodyMuted}`}>
          Portfolio snapshot, alerts, and tax hints — pick up where you left
          off.
        </p>
      </div>

      {err ? (
        <div className={wiseAlertError} role="alert">
          {err}
        </div>
      ) : null}

      <section className="grid gap-4 sm:grid-cols-3">
        <Link href="/portfolio" className={statCard}>
          <div className={`${wiseCaption} uppercase tracking-wide`}>
            Portfolio value
          </div>
          <div
            className={`mt-2 text-2xl font-semibold tracking-tight tabular-nums ${wiseText.ink} [font-feature-settings:'calt'_on]`}
          >
            {portfolio ? `₹${fmtINR(portfolio.total_value_inr)}` : "—"}
          </div>
          <div className={`mt-2 ${wiseSmall}`}>
            P&amp;L ₹
            <span className={`tabular-nums ${wiseText.secondary}`}>
              {portfolio ? fmtINR(portfolio.total_pnl_inr) : "—"}
            </span>
          </div>
        </Link>
        <Link href="/tax" className={statCard}>
          <div className={`${wiseCaption} uppercase tracking-wide`}>
            Tax (FY {new Date().getFullYear()}, est.)
          </div>
          <div
            className={`mt-2 text-2xl font-semibold tracking-tight tabular-nums ${wiseText.ink} [font-feature-settings:'calt'_on]`}
          >
            {taxYear ? `₹${fmtINR(taxYear.total_tax / 100)}` : "—"}
          </div>
          <div className={`mt-2 ${wiseSmall}`}>
            Profit ₹
            <span className={`tabular-nums font-semibold ${wiseText.secondary}`}>
              {taxYear ? fmtINR(taxYear.total_profit / 100) : "—"}
            </span>
            <span className={`mt-1 block text-[11px] font-normal ${wiseText.muted}`}>
              Informational only
            </span>
          </div>
        </Link>
        <Link href="/notifications" className={statCard}>
          <div className={`${wiseCaption} uppercase tracking-wide`}>Inbox</div>
          <div
            className={`mt-2 text-2xl font-semibold tracking-tight tabular-nums ${wiseText.ink} [font-feature-settings:'calt'_on]`}
          >
            {unread}
          </div>
          <div className={`mt-2 ${wiseSmall}`}>Unread alerts</div>
        </Link>
      </section>

      <section
        className={`rounded-[30px] border border-[rgba(14,15,12,0.12)] bg-white p-5 shadow-[rgba(14,15,12,0.12)_0px_0px_0px_1px] md:p-6`}
      >
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[rgba(14,15,12,0.08)] pb-4">
          <h2 className={wiseTitle.card}>Insights</h2>
          <Link href="/portfolio/history" className={`text-sm ${wiseLink}`}>
            Trade history
          </Link>
        </div>
        <ul className="divide-y divide-[rgba(14,15,12,0.08)]">
          {(insights ?? []).slice(0, 5).map((i) => (
            <li key={i.id} className="py-4 first:pt-3">
              <p className={`font-semibold ${wiseText.ink}`}>{i.title}</p>
              <p className={`mt-1 line-clamp-2 text-sm leading-relaxed ${wiseText.secondary}`}>
                {i.description}
              </p>
              {!i.is_read ? (
                <span className="mt-2 inline-block rounded-full bg-[#e2f6d5] px-2.5 py-0.5 text-xs font-semibold text-[#163300] ring-1 ring-[rgba(159,232,112,0.5)]">
                  New
                </span>
              ) : null}
            </li>
          ))}
          {(insights ?? []).length === 0 ? (
            <li className={`py-10 text-center text-sm ${wiseText.muted}`}>
              No insights yet.
            </li>
          ) : null}
        </ul>
      </section>

      <p className={`${wiseSmall} max-w-prose leading-relaxed`}>
        Tax figures are estimates from the in-app engine, not filing advice.{" "}
        <Link href="/support" className={wiseLink}>
          Disclaimers
        </Link>
      </p>
    </div>
  );
}
