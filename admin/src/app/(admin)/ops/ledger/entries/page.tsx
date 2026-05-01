"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import type {
  BooksEntriesResponsePayload,
  BooksEntryLinePayload,
} from "@/lib/api/booksTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState } from "react";

type EntryRow = {
  id: string;
  category: string;
  asset: string;
  amount: string;
  value_inr: string;
  direction: string;
  occurred_at: string;
  reference_id: string;
};

export default function BooksEntriesPage() {
  const [meta, setMeta] = useState<{
    count: number;
    category?: string;
    from?: string;
    to?: string;
  } | null>(null);
  const [rows, setRows] = useState<EntryRow[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        setMeta(null);
        setRows(null);
        const res = await apiJson<BooksEntriesResponsePayload>(
          "/api/v1/books/entries"
        );
        if (cancelled) return;
        setMeta({
          count: res.count ?? res.items?.length ?? 0,
          category: res.category,
          from: res.from,
          to: res.to,
        });
        setRows((res.items ?? []).map(mapEntryToRow));
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Request failed");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const columns = [
    { header: "ID", render: (e: EntryRow) => e.id },
    { header: "Category", render: (e: EntryRow) => e.category },
    { header: "Asset", render: (e: EntryRow) => e.asset },
    { header: "Amount", render: (e: EntryRow) => e.amount },
    { header: "Value (INR)", render: (e: EntryRow) => e.value_inr },
    { header: "Direction", render: (e: EntryRow) => e.direction },
    {
      header: "Occurred",
      render: (e: EntryRow) =>
        e.occurred_at ? new Date(e.occurred_at).toLocaleString() : "—",
    },
    {
      header: "Reference",
      render: (e: EntryRow) => (
        <span className="font-mono text-[11px]" title={e.reference_id}>
          {e.reference_id.length > 14
            ? `${e.reference_id.slice(0, 14)}…`
            : e.reference_id}
        </span>
      ),
    },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Books Entries
      </h1>
      {meta && !loading && !error ? (
        <p className="text-xs text-gray-500 dark:text-gray-400">
          {meta.count} entries
          {meta.category ? (
            <>
              {" "}
              · category filter:{" "}
              <code className="text-[11px]">{meta.category}</code>
            </>
          ) : null}
          {meta.from && meta.to ? (
            <>
              {" "}
              · {meta.from} → {meta.to}
            </>
          ) : null}
        </p>
      ) : null}
      <DataTable
        data={rows}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No ledger entries in range"
      />
    </div>
  );
}

function mapEntryToRow(e: BooksEntryLinePayload): EntryRow {
  const amt = Number(e.amount);
  const amountStr = Number.isFinite(amt)
    ? amt === Math.floor(amt)
      ? String(amt)
      : amt.toFixed(6).replace(/\.?0+$/, "")
    : String(e.amount);
  const vinr = e.value_in_inr;
  return {
    id: e.id,
    category: e.category,
    asset: e.asset,
    amount: amountStr,
    value_inr:
      vinr !== undefined && vinr !== null && Number.isFinite(Number(vinr))
        ? `₹${fmtINR(Number(vinr))}`
        : "—",
    direction: e.direction,
    occurred_at: e.occurred_at,
    reference_id: e.reference_id || "—",
  };
}
