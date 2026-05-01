"use client";

import { apiJson } from "@/lib/api/client";
import {
  wiseAlertWarn,
  wiseBtnPrimary,
  wiseCardSm,
  wiseLink,
  wiseSmall,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
import Link from "next/link";
import React, { useState } from "react";

export default function SupportPage() {
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);

  async function exportMyData() {
    setBusy(true);
    setMsg(null);
    try {
      const [portfolio, insights, tax, ledger] = await Promise.all([
        apiJson<unknown>("/api/v1/portfolio").catch(() => null),
        apiJson<unknown>("/api/v1/insights").catch(() => null),
        apiJson<unknown>(
          `/api/v1/tax/summary/yearly?year=${new Date().getFullYear()}&basis=fy`
        ).catch(() => null),
        apiJson<unknown>("/api/v1/ledger/timeline").catch(() => null),
      ]);
      const blob = new Blob(
        [
          JSON.stringify(
            {
              exported_at: new Date().toISOString(),
              portfolio,
              insights,
              tax_yearly: tax,
              ledger_timeline: ledger,
            },
            null,
            2
          ),
        ],
        { type: "application/json" }
      );
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `my-data-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(url);
      setMsg("Download started (JSON bundle).");
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Export failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="mx-auto max-w-2xl space-y-8">
      <div>
        <h1 className={wiseTitle.page}>Help &amp; trust</h1>
        <p className={`mt-1 text-sm ${wiseText.secondary}`}>
          Disclaimers and a simple data export for your account.
        </p>
      </div>

      <section className={wiseAlertWarn}>
        <h2 className={`font-semibold ${wiseText.ink}`}>
          Tax &amp; investing disclaimers
        </h2>
        <ul className={`mt-2 list-disc space-y-1 pl-5 ${wiseText.secondary}`}>
          <li>
            In-app tax numbers are produced by an automated engine and may not
            match official filings.
          </li>
          <li>Nothing here is legal, tax, or investment advice.</li>
          <li>
            Always verify with a qualified professional and official exchange /
            broker statements.
          </li>
        </ul>
      </section>

      <section className={`${wiseCardSm} p-5`}>
        <h2 className={`font-semibold ${wiseText.ink}`}>Contact</h2>
        <p className={`mt-2 text-sm leading-relaxed ${wiseText.secondary}`}>
          Add your support email, status page, or Discord link in deployment docs
          for your team. This placeholder keeps the UI honest until you wire a
          real channel.
        </p>
      </section>

      <section className={`${wiseCardSm} p-5`}>
        <h2 className={`font-semibold ${wiseText.ink}`}>Download my data</h2>
        <p className={`mt-2 text-sm leading-relaxed ${wiseText.secondary}`}>
          Bundles portfolio, insights, current-year tax summary (FY basis), and
          ledger timeline JSON in one file (best-effort — depends on gateway
          ACL).
        </p>
        <button
          type="button"
          disabled={busy}
          onClick={() => void exportMyData()}
          className={`mt-4 ${wiseBtnPrimary} text-sm`}
        >
          {busy ? "Preparing…" : "Export JSON"}
        </button>
        {msg ? (
          <p className={`mt-2 text-sm ${wiseText.secondary}`} role="status">
            {msg}
          </p>
        ) : null}
      </section>

      <p className={`text-center text-sm ${wiseText.secondary}`}>
        <Link href="/dashboard" className={wiseLink}>
          ← Back to home
        </Link>
      </p>

      <p className={`text-center ${wiseSmall}`}>
        Need to leave? Sign out from Account settings.
      </p>
    </div>
  );
}
