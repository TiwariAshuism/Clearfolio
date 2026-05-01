"use client";

import MaterialIcon from "@/components/MaterialIcon";
import { apiJson } from "@/lib/api/client";
import type { PortfolioSummaryPayload } from "@/lib/api/portfolioTypes";
import { wiseAlertError, wiseLink, wiseText } from "@/lib/design/wise";
import {
  stitchBody,
  stitchCaption,
  stitchCard,
  stitchCardTitle,
  stitchHero,
  stitchRing,
  stitchSectionTitle,
  stitchSubHeading,
} from "@/lib/design/stitch";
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

const insightIcons = ["auto_graph", "shield", "database"] as const;

export default function DashboardPage() {
  const [portfolio, setPortfolio] = useState<PortfolioSummaryPayload | null>(
    null
  );
  const [insights, setInsights] = useState<Insight[] | null>(null);
  const [notifUnread, setNotifUnread] = useState<number | null>(null);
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
        const [p, ins, ty, notifs] = await Promise.all([
          apiJson<PortfolioSummaryPayload>("/api/v1/portfolio").catch(() => null),
          apiJson<Insight[]>("/api/v1/insights").catch(() => []),
          apiJson<{ total_profit: number; total_tax: number }>(
            `/api/v1/tax/summary/yearly?year=${y}&basis=fy`
          ).catch(() => null),
          apiJson<{ items: Array<{ status?: string }> }>(
            "/api/v1/notifications?limit=50"
          ).catch(() => ({ items: [] })),
        ]);
        if (cancelled) return;
        setPortfolio(p);
        setInsights(Array.isArray(ins) ? ins : []);
        setTaxYear(ty);
        const items = notifs.items ?? [];
        const nu = items.filter((i) => {
          const s = (i.status ?? "").toLowerCase();
          return s !== "read" && s !== "opened" && s !== "clicked";
        }).length;
        setNotifUnread(nu);
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : "Failed to load");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const insightsUnread = (insights ?? []).filter((i) => !i.is_read).length;
  const inboxDisplay =
    notifUnread !== null ? notifUnread : insightsUnread;

  return (
    <div className="space-y-10 sm:space-y-12">
      <section className={stitchHero}>
        <div
          className="pointer-events-none absolute right-0 top-0 h-full w-1/2 opacity-[0.18]"
          aria-hidden
        >
          <div className="absolute inset-0 bg-gradient-to-l from-[#9fe870]/30 via-transparent to-transparent" />
          <div className="absolute right-[10%] top-[15%] h-48 w-48 rounded-full bg-[#cdffad]/40 blur-3xl" />
          <div className="absolute bottom-[10%] right-[20%] h-32 w-32 rounded-full bg-[#9fe870]/25 blur-2xl" />
        </div>
        <div className="relative z-10 max-w-2xl space-y-4">
          <h1 className={stitchSectionTitle}>Home</h1>
          <p className={`max-w-lg ${stitchBody} text-[#163300]/85`}>
            Welcome back. Your portfolio, tax context, and inbox stay in sync —
            explore performance and obligations below.
          </p>
        </div>
      </section>

      {err ? (
        <div className={wiseAlertError} role="alert">
          {err}
        </div>
      ) : null}

      <section className="grid grid-cols-1 gap-6 md:grid-cols-3 md:gap-8">
        <Link
          href="/portfolio"
          className={`${stitchCard} block transition-transform duration-150 hover:scale-[1.02]`}
        >
          <div className="flex items-start justify-between">
            <span className={stitchCaption}>Portfolio value</span>
            <MaterialIcon
              name="account_balance_wallet"
              className="text-[#9fe870]"
              filled
              size={26}
            />
          </div>
          <div className="mt-4 space-y-1">
            <p className={`${stitchSubHeading} tabular-nums`}>
              {portfolio ? `₹${fmtINR(portfolio.total_value_inr)}` : "—"}
            </p>
            <div className="flex flex-wrap items-center gap-2">
              <MaterialIcon
                name="trending_up"
                className="text-[#054d28]"
                size={18}
              />
              <span className="text-[18px] font-semibold text-[#054d28] [font-feature-settings:'calt'_on]">
                P&amp;L ₹
                <span className="tabular-nums">
                  {portfolio ? fmtINR(portfolio.total_pnl_inr) : "—"}
                </span>
              </span>
            </div>
          </div>
        </Link>

        <Link
          href="/tax"
          className={`${stitchCard} block transition-transform duration-150 hover:scale-[1.02]`}
        >
          <div className="flex items-start justify-between">
            <div>
              <span className={stitchCaption}>Estimated tax</span>
              <p className="mt-1 text-[10px] font-bold uppercase tracking-tighter text-[#868685]">
                FY {new Date().getFullYear()}
              </p>
            </div>
            <MaterialIcon name="receipt_long" className="text-[#ffc091]" size={26} />
          </div>
          <div className="mt-4 space-y-1">
            <p className={`${stitchSubHeading} tabular-nums`}>
              {taxYear ? `₹${fmtINR(taxYear.total_tax / 100)}` : "—"}
            </p>
            <p className={`text-[14px] font-semibold text-[#0e0f0c]/60 [font-feature-settings:'calt'_on]`}>
              Profit line: ₹
              <span className="tabular-nums">
                {taxYear ? fmtINR(taxYear.total_profit / 100) : "—"}
              </span>
            </p>
            <p className="mt-2 text-[13px] italic text-[#868685]">
              Informational only
            </p>
          </div>
        </Link>

        <Link
          href="/notifications"
          className={`${stitchCard} block transition-transform duration-150 hover:scale-[1.02]`}
        >
          <div className="flex items-start justify-between">
            <span className={stitchCaption}>Inbox</span>
            <MaterialIcon name="mail" className="text-[#163300]" size={26} />
          </div>
          <div className="mt-4 space-y-1">
            <p className={`${stitchSubHeading} normal-case tracking-normal`}>
              <span className="tabular-nums">{inboxDisplay}</span> unread
            </p>
            {insightsUnread > 0 ? (
              <p className={`text-[14px] font-semibold ${wiseText.secondary}`}>
                {insightsUnread} new in insights feed
              </p>
            ) : (
              <p className={`text-[14px] font-semibold ${wiseText.secondary}`}>
                Alerts &amp; messages
              </p>
            )}
          </div>
        </Link>
      </section>

      <section className="grid grid-cols-1 gap-6 lg:grid-cols-12 lg:gap-8">
        <div className="overflow-hidden rounded-[2rem] bg-white lg:col-span-8 ring-1 ring-[rgba(14,15,12,0.12)]">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#e0e4d7] px-6 py-5 sm:px-8">
            <h2 className={stitchCardTitle}>Insights</h2>
            <Link
              href="/portfolio/history"
              className="border-b-2 border-[#2f6c00] text-[14px] font-semibold uppercase tracking-wide text-[#2f6c00] [font-feature-settings:'calt'_on]"
            >
              View history
            </Link>
          </div>
          <ul className="divide-y divide-[#e0e4d7]">
            {(insights ?? []).slice(0, 5).map((i, idx) => (
              <li
                key={i.id}
                className="flex items-center justify-between gap-4 px-6 py-5 transition-colors hover:bg-[#e2f6d5]/20 sm:px-8"
              >
                <div className="flex min-w-0 flex-1 items-center gap-4">
                  <div
                    className={`flex h-12 w-12 shrink-0 items-center justify-center rounded-full ${
                      idx % 3 === 0 ? "bg-[#cdffad]" : "bg-[#e8ebe6]"
                    }`}
                  >
                    <MaterialIcon
                      name={insightIcons[idx % 3]!}
                      className={idx % 3 === 0 ? "text-[#163300]" : "text-[#5e5f5a]"}
                      size={24}
                    />
                  </div>
                  <div className="min-w-0">
                    <p className="font-semibold text-[#0e0f0c] [font-feature-settings:'calt'_on]">
                      {i.title}
                    </p>
                    <p className="mt-0.5 text-[14px] font-semibold leading-snug text-[#5e5f5a] [font-feature-settings:'calt'_on]">
                      {i.description}
                    </p>
                  </div>
                </div>
                {!i.is_read ? (
                  <span className="shrink-0 rounded-full bg-[#9fe870] px-3 py-1 text-[10px] font-black uppercase tracking-widest text-[#163300]">
                    New
                  </span>
                ) : (
                  <span className="shrink-0 text-[14px] font-semibold text-[#868685]">
                    {new Date(i.created_at).toLocaleDateString()}
                  </span>
                )}
              </li>
            ))}
            {(insights ?? []).length === 0 ? (
              <li className="px-8 py-14 text-center text-[14px] font-semibold text-[#868685]">
                No insights yet.
              </li>
            ) : null}
          </ul>
        </div>

        <div className="relative flex flex-col justify-between overflow-hidden rounded-[2rem] bg-[#163300] p-6 text-white sm:p-8 lg:col-span-4">
          <div className="relative z-10">
            <h3 className={`${stitchCardTitle} mb-3 text-white`}>
              Trust &amp; export
            </h3>
            <p className={`${stitchBody} mb-8 text-white/75`}>
              Download your data bundle and read disclaimers — transparency over
              hype.
            </p>
            <div className="rounded-[1rem] border border-white/10 bg-white/10 p-6 backdrop-blur-md">
              <div className="mb-2 flex items-center justify-between">
                <span className="text-[10px] font-black uppercase tracking-widest text-white/90">
                  Portfolio value
                </span>
                <MaterialIcon
                  name="verified_user"
                  className="text-[#9fe870]"
                  filled
                  size={20}
                />
              </div>
              <p className="text-2xl font-bold tabular-nums tracking-tight">
                {portfolio ? `₹${fmtINR(portfolio.total_value_inr)}` : "—"}
              </p>
            </div>
          </div>
          <Link
            href="/support"
            className="relative z-10 mt-8 rounded-full bg-[#9fe870] py-4 text-center text-sm font-bold uppercase tracking-widest text-[#163300] transition-transform hover:scale-105 active:scale-95"
          >
            Help &amp; export
          </Link>
          <div
            className="pointer-events-none absolute -bottom-10 -right-10 h-48 w-48 rounded-full bg-[#9fe870]/10 blur-3xl"
            aria-hidden
          />
        </div>
      </section>

      <footer className={`rounded-[2rem] border border-[#e0e4d7] bg-white px-6 py-6 sm:px-8 ${stitchRing}`}>
        <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
          <p className="max-w-3xl text-center text-[14px] font-semibold leading-relaxed text-[#868685] [font-feature-settings:'calt'_on] md:text-left">
            Virtual digital assets are volatile. Tax figures here are estimates
            from the in-app engine, not filing advice. Past performance does not
            predict future results.
          </p>
          <nav className="flex flex-wrap justify-center gap-6 md:justify-end">
            <span className="text-[14px] font-semibold text-[#5e5f5a]">
              <Link href="/support" className={wiseLink}>
                Support
              </Link>
            </span>
            <span className="text-[14px] font-semibold text-[#5e5f5a]">
              <Link href="/tax" className={wiseLink}>
                Tax center
              </Link>
            </span>
          </nav>
        </div>
      </footer>
    </div>
  );
}
