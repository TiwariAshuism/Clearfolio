"use client";

import MaterialIcon from "@/components/MaterialIcon";
import {
  stitchCanvas,
  stitchHeader,
  stitchMobileDock,
  stitchNavActive,
  stitchNavInactive,
  stitchPrimaryPill,
} from "@/lib/design/stitch";
import Link from "next/link";
import { usePathname } from "next/navigation";
import React from "react";

const desktopLinks = [
  { href: "/dashboard", label: "Dashboard" },
  { href: "/portfolio", label: "Portfolio" },
  { href: "/tax", label: "Tax Hub" },
  { href: "/notifications", label: "Inbox" },
  { href: "/connections", label: "Data" },
];

const mobileLinks = [
  { href: "/dashboard", short: "Home", icon: "grid_view" },
  { href: "/portfolio", short: "Portfolio", icon: "account_balance_wallet" },
  { href: "/tax", short: "Taxes", icon: "receipt_long" },
  { href: "/notifications", short: "Mail", icon: "move_to_inbox" },
  { href: "/settings", short: "Account", icon: "person" },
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
    <div
      className={`flex min-h-dvh flex-col ${stitchCanvas} pb-[calc(5.5rem+env(safe-area-inset-bottom))] md:pb-8`}
    >
      <header className={stitchHeader}>
        <div className="mx-auto flex w-full max-w-[1440px] items-center justify-between gap-4 px-4 py-3 sm:px-8 sm:py-4">
          <div className="flex min-w-0 items-center gap-6 md:gap-8">
            <Link
              href="/dashboard"
              className="shrink-0 text-xl font-black uppercase tracking-tighter text-[#0e0f0c] outline-none [font-feature-settings:'calt'_on] focus-visible:ring-2 focus-visible:ring-[#9fe870] focus-visible:ring-offset-2 sm:text-2xl"
            >
              Crypto
            </Link>
            <nav
              className="hidden flex-wrap items-center gap-6 lg:flex"
              aria-label="Main"
            >
              {desktopLinks.map((l) => {
                const active = isActive(pathname, l.href);
                return (
                  <Link
                    key={l.href}
                    href={l.href}
                    className={`text-sm transition-transform duration-100 active:scale-95 ${
                      active ? stitchNavActive : stitchNavInactive
                    }`}
                  >
                    {l.label}
                  </Link>
                );
              })}
            </nav>
          </div>
          <div className="flex shrink-0 items-center gap-2 sm:gap-4">
            <Link
              href="/connections"
              className={`hidden md:inline-flex ${stitchPrimaryPill} text-xs sm:text-sm`}
            >
              Connect data
            </Link>
            <Link
              href="/settings"
              className="rounded-full p-2 text-[#163300] transition-colors hover:bg-[#e2f6d5]/60 active:scale-95"
              aria-label="Settings"
            >
              <MaterialIcon name="settings" size={22} />
            </Link>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-[1440px] flex-1 px-4 py-8 sm:px-8 sm:py-12">
        {children}
      </main>

      <nav className={stitchMobileDock} aria-label="Primary">
        {mobileLinks.map((l) => {
          const active = isActive(pathname, l.href);
          return (
            <Link
              key={l.href}
              href={l.href}
              className={`flex min-w-0 flex-col items-center justify-center rounded-full px-3 py-2 transition-all duration-150 active:scale-90 ${
                active
                  ? "scale-110 bg-[#9fe870] text-[#0e0f0c]"
                  : "text-[#0e0f0c]/40 hover:bg-[#9fe870]/20"
              }`}
            >
              <MaterialIcon name={l.icon} size={22} />
              <span className="mt-0.5 max-w-[4.5rem] truncate text-center font-bold text-[10px] uppercase tracking-widest">
                {l.short}
              </span>
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
