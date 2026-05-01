"use client";

import Link from "next/link";
import React from "react";

type LinkItem = { href: string; label: string; hint?: string };

type LinkSection = { title: string; items: LinkItem[] };

const sections: LinkSection[] = [
  {
    title: "Users",
    items: [
      { href: "/ops/users", label: "Users", hint: "GET /api/v1/admin/users" },
    ],
  },
  {
    title: "Audit",
    items: [
      {
        href: "/ops/audit-logs",
        label: "Audit logs",
        hint: "GET /api/v1/admin/audit-logs (gateway)",
      },
    ],
  },
  {
    title: "Tax",
    items: [
      {
        href: "/ops/tax-summary",
        label: "Yearly summary",
        hint: "GET /api/v1/tax/summary/yearly",
      },
      {
        href: "/ops/tax-summary/monthly",
        label: "Monthly summary",
        hint: "GET /api/v1/tax/summary/monthly",
      },
      {
        href: "/ops/tax-summary/detailed-report",
        label: "Tax detailed report",
        hint: "Yearly + monthly + per-match tax/TDS explain",
      },
      { href: "/ops/tax-summary/realized", label: "Realized", hint: "GET /api/v1/tax/realized" },
      { href: "/ops/tax-summary/unmatched", label: "Unmatched", hint: "GET /api/v1/tax/unmatched" },
      {
        href: "/ops/tax-summary/schedule-vda",
        label: "Schedule VDA",
        hint: "GET /api/v1/tax/reports/schedule-vda",
      },
      {
        href: "/ops/tax-summary/income-events",
        label: "Income events",
        hint: "GET /api/v1/tax/income-events",
      },
      {
        href: "/ops/tax-summary/raw-records",
        label: "Raw records",
        hint: "GET /api/v1/tax/raw-records",
      },
      { href: "/ops/tax-summary/what-if", label: "What-if", hint: "GET /api/v1/tax/what-if" },
      { href: "/ops/tax-summary/health", label: "Tax health", hint: "GET /api/v1/tax/health" },
      {
        href: "/ops/tax-summary/actions",
        label: "Tax actions",
        hint: "POST /internal/tax/recompute, POST /internal/tax/tds/import",
      },
    ],
  },
  {
    title: "Portfolio",
    items: [
      { href: "/ops/portfolio", label: "Overview", hint: "GET /api/v1/portfolio" },
      { href: "/ops/portfolio/history", label: "History", hint: "GET /api/v1/portfolio/history" },
      { href: "/ops/portfolio/health", label: "Portfolio health", hint: "GET /api/v1/portfolio/health" },
    ],
  },
  {
    title: "Ledger",
    items: [
      { href: "/ops/ledger", label: "Timeline", hint: "GET /api/v1/ledger/timeline" },
      { href: "/ops/ledger/summary", label: "Books summary", hint: "GET /api/v1/books/summary" },
      { href: "/ops/ledger/entries", label: "Books entries", hint: "GET /api/v1/books/entries" },
      { href: "/ops/ledger/cashflow", label: "Cashflow", hint: "GET /api/v1/ledger/cashflow" },
      { href: "/ops/ledger/daily", label: "Daily", hint: "GET /api/v1/ledger/daily" },
      { href: "/ops/ledger/ingest", label: "Ledger ingest", hint: "POST /internal/ledger/ingest" },
    ],
  },
  {
    title: "Pipeline",
    items: [
      { href: "/ops/pipeline", label: "Health", hint: "GET /api/v1/pipeline/health" },
      { href: "/ops/pipeline/upload", label: "CSV upload", hint: "POST /internal/pipeline/csv/upload" },
      { href: "/ops/pipeline/binance", label: "Binance ingest", hint: "POST /internal/pipeline/binance/trade" },
      { href: "/ops/pipeline/csv-json", label: "CSV JSON ingest", hint: "POST /internal/pipeline/csv/trades" },
      { href: "/ops/pipeline/manual", label: "Manual ingest", hint: "POST /internal/pipeline/ingest" },
    ],
  },
  {
    title: "Insights",
    items: [
      { href: "/ops/insights", label: "Insights list", hint: "GET /api/v1/insights" },
      { href: "/ops/insights/health", label: "Insights health", hint: "GET /api/v1/insights/health" },
    ],
  },
  {
    title: "Prices",
    items: [
      { href: "/ops/prices", label: "Batch prices", hint: "GET /api/v1/prices" },
      { href: "/ops/prices/health", label: "Price health", hint: "GET /api/v1/price/health" },
      {
        href: "/ops/prices/actions",
        label: "Price actions",
        hint: "POST /internal/price/reload-scheduler",
      },
    ],
  },
  {
    title: "Notifications",
    items: [{ href: "/ops/notifications", label: "Notifications", hint: "Backlog / placeholder" }],
  },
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
      <div className="grid gap-3 lg:grid-cols-2">
        {sections.map((section) => (
          <div
            key={section.title}
            className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900"
          >
            <h2 className="mb-3 text-sm font-semibold text-gray-900 dark:text-white">
              {section.title}
            </h2>
            <ul className="grid gap-2 sm:grid-cols-2">
              {section.items.map((l) => (
                <li key={l.href}>
                  <Link
                    href={l.href}
                    className="block rounded-lg border border-gray-200 bg-white p-3 text-sm font-medium text-brand-700 shadow-theme-xs hover:bg-gray-50 dark:border-gray-800 dark:bg-gray-950 dark:text-brand-300 dark:hover:bg-gray-800"
                  >
                    <div>{l.label}</div>
                    {l.hint ? (
                      <div className="mt-1 text-xs font-normal text-gray-500 dark:text-gray-400">
                        {l.hint}
                      </div>
                    ) : null}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </div>
  );
}
