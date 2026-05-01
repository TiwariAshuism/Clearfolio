"use client";

import {
  wiseLogoChipSm,
  wiseNavDesktopActive,
  wiseNavDesktopInactive,
  wiseRing,
  wiseSmall,
  wiseText,
} from "@/lib/design/wise";
import Link from "next/link";
import { usePathname } from "next/navigation";
import React from "react";

const links = [
  { href: "/dashboard", label: "Home", short: "Home" },
  { href: "/portfolio", label: "Portfolio", short: "Port." },
  { href: "/tax", label: "Tax", short: "Tax" },
  { href: "/notifications", label: "Inbox", short: "Inbox" },
  { href: "/connections", label: "Data", short: "Data" },
  { href: "/settings", label: "Account", short: "You" },
];

function isActive(pathname: string, href: string) {
  return pathname === href || pathname.startsWith(`${href}/`);
}

export default function AppShell({
  children,
}: {
  children: React.ReactNode;
}) {
  const pathname = usePathname();

  return (
    <div className="flex min-h-dvh flex-col bg-[#e8ebe6] pb-[calc(4.25rem+env(safe-area-inset-bottom))] md:pb-6">
      <header
        className={`sticky top-0 z-40 border-b border-[rgba(14,15,12,0.12)] bg-white/90 backdrop-blur-md md:relative md:bg-white/85 ${wiseRing}`}
      >
        <div className="mx-auto flex max-w-5xl items-center justify-between gap-3 px-4 py-3 md:py-3.5">
          <Link
            href="/dashboard"
            className="group flex items-center gap-2.5 rounded-full outline-none focus-visible:ring-2 focus-visible:ring-[#9fe870]/50 focus-visible:ring-offset-2"
          >
            <span className={wiseLogoChipSm} aria-hidden>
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
          <nav
            className="hidden flex-wrap justify-end gap-1 md:flex"
            aria-label="Main"
          >
            {links.map((l) => {
              const active = isActive(pathname, l.href);
              return (
                <Link
                  key={l.href}
                  href={l.href}
                  className={active ? wiseNavDesktopActive : wiseNavDesktopInactive}
                >
                  {l.label}
                </Link>
              );
            })}
            <Link href="/support" className={wiseNavDesktopInactive}>
              Help
            </Link>
          </nav>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-6 md:py-8">
        {children}
      </main>

      <nav
        className={`fixed bottom-0 left-0 right-0 z-40 flex border-t border-[rgba(14,15,12,0.12)] bg-white/95 pb-[env(safe-area-inset-bottom)] backdrop-blur-md md:hidden ${wiseRing}`}
        aria-label="Primary"
      >
        {links.slice(0, 5).map((l) => {
          const active = isActive(pathname, l.href);
          return (
            <Link
              key={l.href}
              href={l.href}
              className={`relative flex min-h-[3.25rem] flex-1 flex-col items-center justify-center gap-0.5 pt-1 text-[11px] font-semibold transition-colors [font-feature-settings:'calt'_on] ${
                active ? "text-[#163300]" : "text-[#868685]"
              }`}
            >
              {active ? (
                <span
                  className="absolute top-0 h-0.5 w-10 rounded-full bg-[#9fe870]"
                  aria-hidden
                />
              ) : null}
              <span>{l.short}</span>
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
