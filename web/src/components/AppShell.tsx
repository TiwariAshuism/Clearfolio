"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import React from "react";

const links = [
  { href: "/dashboard", label: "Home" },
  { href: "/portfolio", label: "Portfolio" },
  { href: "/tax", label: "Tax" },
  { href: "/notifications", label: "Inbox" },
  { href: "/connections", label: "Data" },
  { href: "/settings", label: "Account" },
];

export default function AppShell({
  children,
}: {
  children: React.ReactNode;
}) {
  const pathname = usePathname();

  return (
    <div className="flex min-h-dvh flex-col pb-20 md:pb-6">
      <header className="sticky top-0 z-40 border-b border-zinc-200 bg-white/90 backdrop-blur md:relative">
        <div className="mx-auto flex max-w-5xl items-center justify-between gap-3 px-4 py-3">
          <Link href="/dashboard" className="font-semibold text-zinc-900">
            Crypto
          </Link>
          <nav className="hidden flex-wrap justify-end gap-1 md:flex">
            {links.map((l) => {
              const active =
                pathname === l.href || pathname.startsWith(l.href + "/");
              return (
                <Link
                  key={l.href}
                  href={l.href}
                  className={`rounded-lg px-3 py-2 text-sm font-medium ${
                    active
                      ? "bg-blue-600 text-white"
                      : "text-zinc-600 hover:bg-zinc-100"
                  }`}
                >
                  {l.label}
                </Link>
              );
            })}
            <Link
              href="/support"
              className="rounded-lg px-3 py-2 text-sm font-medium text-zinc-600 hover:bg-zinc-100"
            >
              Help
            </Link>
          </nav>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-6">{children}</main>

      <nav className="fixed bottom-0 left-0 right-0 z-40 flex border-t border-zinc-200 bg-white md:hidden">
        {links.slice(0, 5).map((l) => {
          const active =
            pathname === l.href || pathname.startsWith(l.href + "/");
          return (
            <Link
              key={l.href}
              href={l.href}
              className={`flex-1 py-3 text-center text-xs font-medium ${
                active ? "text-blue-600" : "text-zinc-500"
              }`}
            >
              {l.label}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
