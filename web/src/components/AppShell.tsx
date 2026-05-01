"use client";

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
    <div className="flex min-h-dvh flex-col bg-[var(--surface)] pb-[calc(4.25rem+env(safe-area-inset-bottom))] md:pb-6">
      <header className="sticky top-0 z-40 border-b border-zinc-200/80 bg-white/85 backdrop-blur-md md:relative md:bg-white/75">
        <div className="mx-auto flex max-w-5xl items-center justify-between gap-3 px-4 py-3 md:py-3.5">
          <Link
            href="/dashboard"
            className="group flex items-center gap-2.5 rounded-xl outline-none ring-offset-2 focus-visible:ring-2 focus-visible:ring-blue-500"
          >
            <span
              className="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-blue-600 to-indigo-600 text-sm font-bold text-white shadow-md shadow-blue-600/25"
              aria-hidden
            >
              C
            </span>
            <span className="flex flex-col leading-tight">
              <span className="text-sm font-semibold tracking-tight text-zinc-900">
                Crypto
              </span>
              <span className="hidden text-[11px] font-medium text-zinc-500 sm:block">
                Portfolio &amp; tax
              </span>
            </span>
          </Link>
          <nav className="hidden flex-wrap justify-end gap-1 md:flex" aria-label="Main">
            {links.map((l) => {
              const active = isActive(pathname, l.href);
              return (
                <Link
                  key={l.href}
                  href={l.href}
                  className={`rounded-xl px-3.5 py-2 text-sm font-medium transition-colors duration-150 ${
                    active
                      ? "bg-zinc-900 text-white shadow-sm"
                      : "text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900"
                  }`}
                >
                  {l.label}
                </Link>
              );
            })}
            <Link
              href="/support"
              className="rounded-xl px-3.5 py-2 text-sm font-medium text-zinc-600 transition-colors hover:bg-zinc-100 hover:text-zinc-900"
            >
              Help
            </Link>
          </nav>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-6 md:py-8">
        {children}
      </main>

      <nav
        className="fixed bottom-0 left-0 right-0 z-40 flex border-t border-zinc-200/90 bg-white/95 pb-[env(safe-area-inset-bottom)] shadow-[0_-12px_40px_-28px_rgba(15,23,42,0.35)] backdrop-blur-md md:hidden"
        aria-label="Primary"
      >
        {links.slice(0, 5).map((l) => {
          const active = isActive(pathname, l.href);
          return (
            <Link
              key={l.href}
              href={l.href}
              className={`relative flex min-h-[3.25rem] flex-1 flex-col items-center justify-center gap-0.5 pt-1 text-[11px] font-semibold transition-colors ${
                active ? "text-blue-600" : "text-zinc-500"
              }`}
            >
              {active ? (
                <span
                  className="absolute top-0 h-0.5 w-10 rounded-full bg-blue-600"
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
