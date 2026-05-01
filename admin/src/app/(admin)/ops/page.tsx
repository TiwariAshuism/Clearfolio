"use client";

import Link from "next/link";
import React from "react";

const links = [
  { href: "/ops/users", label: "Users (GET /api/v1/admin/users)" },
  { href: "/ops/tax-summary", label: "Tax yearly summary" },
  { href: "/ops/portfolio", label: "Portfolio" },
  { href: "/ops/ledger", label: "Ledger timeline" },
  { href: "/ops/insights", label: "Insights" },
  { href: "/ops/prices", label: "Prices" },
];

export default function OpsHomePage() {
  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-xl font-semibold text-gray-900 dark:text-white">
          Crypto ops (via API gateway)
        </h1>
        <p className="mt-1 text-sm text-gray-600 dark:text-gray-400">
          All calls use <code>NEXT_PUBLIC_API_BASE_URL</code> with your JWT.
          Admins can set <code>X-Act-As-User</code> in the banner above.
        </p>
      </div>
      <ul className="grid gap-3 sm:grid-cols-2">
        {links.map((l) => (
          <li key={l.href}>
            <Link
              href={l.href}
              className="block rounded-xl border border-gray-200 bg-white p-4 text-sm font-medium text-brand-700 shadow-theme-xs hover:bg-gray-50 dark:border-gray-800 dark:bg-gray-900 dark:text-brand-300 dark:hover:bg-gray-800"
            >
              {l.label}
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
