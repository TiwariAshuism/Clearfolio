"use client";

import Link from "next/link";
import {
  wiseBodyMuted,
  wiseBtnPrimary,
  wiseBtnSecondary,
  wiseCaption,
  wiseCard,
  wiseDisplay,
  wiseLink,
  wiseLogoChip,
  wiseLogoChipSm,
  wiseRadius,
  wiseRing,
  wiseSectionHeading,
  wiseSmall,
  wiseText,
} from "@/lib/design/wise";

const features = [
  {
    title: "Portfolio at a glance",
    body: "Holdings, unrealized P&amp;L, and history — tuned for quick confidence checks.",
    href: "/signin",
  },
  {
    title: "Tax center",
    body: "FY summaries, realized gains, and Schedule VDA CSV — clearly labeled as informational.",
    href: "/signin",
  },
  {
    title: "Alerts &amp; inbox",
    body: "Stay on top of account messages and portfolio insights in one stream.",
    href: "/signin",
  },
];

const steps = [
  "Create an account and sign in securely.",
  "Connect your trades data (CSV upload where enabled).",
  "Review portfolio, tax estimates, and alerts anytime.",
];

export default function MarketingHome() {
  return (
    <div className="min-h-dvh bg-[#f7fbed]">
      <header
        className={`sticky top-0 z-40 border-b border-[#0e0f0c]/10 bg-[#fcfcfc]/95 backdrop-blur-md ring-1 ring-[#0e0f0c]/5`}
      >
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3.5 md:py-4">
          <Link
            href="/"
            className="group flex items-center gap-2.5 rounded-full outline-none focus-visible:ring-2 focus-visible:ring-[#9fe870]/60 focus-visible:ring-offset-2"
          >
            <span className={wiseLogoChip} aria-hidden>
              C
            </span>
            <span className="flex flex-col leading-tight">
              <span
                className={`text-sm font-semibold tracking-tight ${wiseText.ink}`}
              >
                Crypto
              </span>
              <span className={`hidden text-[11px] sm:block ${wiseSmall}`}>
                Portfolio &amp; tax
              </span>
            </span>
          </Link>
          <nav className="flex items-center gap-2 sm:gap-3">
            <Link href="/signin" className={`${wiseBtnSecondary} px-4 py-2 text-sm`}>
              Sign in
            </Link>
            <Link href="/signup" className={`${wiseBtnPrimary} px-4 py-2 text-sm`}>
              Get started
            </Link>
          </nav>
        </div>
      </header>

      <main>
        <section className="mx-auto max-w-6xl px-4 pb-16 pt-12 md:pb-24 md:pt-16">
          <p className={`${wiseCaption} mb-4 text-[#163300]`}>
            Built for clarity — not noise
          </p>
          <h1 className={`${wiseDisplay.hero} max-w-4xl`}>
            Money without borders — for your crypto stack.
          </h1>
          <p
            className={`mt-6 max-w-xl text-[1.125rem] leading-relaxed ${wiseText.secondary} [font-feature-settings:'calt'_on]`}
          >
            See holdings, estimated tax context, and alerts in one calm place.
            Sign in to reach your dashboard, or create an account to begin.
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <Link href="/signup" className={wiseBtnPrimary}>
              Create account
            </Link>
            <Link href="/signin" className={wiseBtnSecondary}>
              I already have one
            </Link>
          </div>
        </section>

        <section
          className={`mx-4 mb-16 rounded-[40px] border border-[rgba(14,15,12,0.12)] bg-[#e8ebe6]/70 px-4 py-14 md:mx-auto md:max-w-6xl md:px-10 ${wiseRing}`}
        >
          <h2 className={`${wiseDisplay.section} mb-10 text-center`}>
            Everything you need on the user side
          </h2>
          <ul className="grid gap-5 md:grid-cols-3">
            {features.map((f) => (
              <li key={f.title}>
                <Link
                  href={f.href}
                  className={`block h-full ${wiseCard} transition-transform duration-150 hover:scale-[1.02]`}
                >
                  <h3 className={`text-lg font-black tracking-tight ${wiseText.ink}`}>
                    {f.title}
                  </h3>
                  <p
                    className={`mt-2 ${wiseBodyMuted}`}
                    dangerouslySetInnerHTML={{ __html: f.body }}
                  />
                  <span className={`mt-4 inline-block ${wiseLink}`}>
                    Open app →
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>

        <section className="mx-auto max-w-6xl px-4 pb-20 md:pb-28">
          <div className={`${wiseRadius.section} border border-[rgba(14,15,12,0.12)] bg-white p-8 md:p-12 ${wiseRing}`}>
            <h2 className={wiseSectionHeading}>How it flows</h2>
            <ol className="mt-8 space-y-5 md:grid md:grid-cols-3 md:gap-8 md:space-y-0">
              {steps.map((s, i) => (
                <li key={s} className="flex gap-4 md:flex-col md:gap-3">
                  <span
                    className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#9fe870] text-sm font-black text-[#163300]"
                    aria-hidden
                  >
                    {i + 1}
                  </span>
                  <p className={`text-[1.0625rem] font-semibold leading-snug ${wiseText.secondary} [font-feature-settings:'calt'_on]`}>
                    {s}
                  </p>
                </li>
              ))}
            </ol>
          </div>
        </section>
      </main>

      <footer className="border-t border-[rgba(14,15,12,0.12)] bg-[#e8ebe6]/40 py-10">
        <div className="mx-auto flex max-w-6xl flex-col gap-6 px-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <span className={wiseLogoChipSm} aria-hidden>
              C
            </span>
            <span className={`text-sm font-semibold ${wiseText.ink}`}>Crypto</span>
          </div>
          <nav className="flex flex-wrap gap-x-6 gap-y-2 text-sm font-semibold">
            <Link href="/support" className={wiseLink}>
              Help &amp; export
            </Link>
            <Link href="/signin" className={wiseLink}>
              Sign in
            </Link>
            <Link href="/signup" className={wiseLink}>
              Sign up
            </Link>
          </nav>
          <p className={`text-xs ${wiseSmall}`}>
            Tax figures in-app are informational only.
          </p>
        </div>
      </footer>
    </div>
  );
}
