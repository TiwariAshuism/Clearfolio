"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import type { PricesBatchPayload, PriceQuotePayload } from "@/lib/api/priceTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState } from "react";

/** Default batch aligned with typical compose `TOP_ASSETS`; override via input. */
const DEFAULT_ASSETS_CSV = "BTC,ETH,SOL,BNB,XRP";

type Row = {
  asset: string;
  price: string;
  currency: string;
  timestamp: string;
  source: string;
};

export default function OpsPricesPage() {
  const [assetsDraft, setAssetsDraft] = useState(DEFAULT_ASSETS_CSV);
  const [appliedCsv, setAppliedCsv] = useState(DEFAULT_ASSETS_CSV);
  const [rows, setRows] = useState<Row[] | null>(null);
  const [metaCount, setMetaCount] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        setRows(null);
        const csv = appliedCsv.trim() || DEFAULT_ASSETS_CSV;
        const q = new URLSearchParams({ assets: csv });
        const res = await apiJson<PricesBatchPayload>(
          `/api/v1/prices?${q.toString()}`
        );
        if (cancelled) return;
        setMetaCount(res.count ?? res.assets?.length ?? 0);
        setRows(
          (res.assets ?? []).map((q: PriceQuotePayload) => ({
            asset: q.asset,
            price: fmtINR(Number(q.price)),
            currency: q.currency ?? "INR",
            timestamp: q.timestamp,
            source: q.source ?? "—",
          }))
        );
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
  }, [appliedCsv]);

  const columns = [
    { header: "Asset", render: (p: Row) => p.asset },
    {
      header: "Price",
      render: (p: Row) => (
        <span>
          ₹{p.price}{" "}
          <span className="text-xs text-gray-500 dark:text-gray-400">
            ({p.currency})
          </span>
        </span>
      ),
    },
    {
      header: "Last updated",
      render: (p: Row) =>
        p.timestamp ? new Date(p.timestamp).toLocaleString() : "—",
    },
    { header: "Source", render: (p: Row) => p.source },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Market Prices
      </h1>
      <div className="flex max-w-xl flex-col gap-2 sm:flex-row sm:items-end">
        <div className="min-w-0 flex-1">
          <label
            htmlFor="prices-assets"
            className="mb-1 block text-xs text-gray-600 dark:text-gray-400"
          >
            Assets (comma-separated, required by API)
          </label>
          <input
            id="prices-assets"
            type="text"
            value={assetsDraft}
            onChange={(e) => setAssetsDraft(e.target.value)}
            className="h-10 w-full rounded-lg border border-gray-200 bg-white px-3 font-mono text-sm text-gray-900 placeholder:text-gray-400 dark:border-gray-700 dark:bg-gray-950 dark:text-white dark:placeholder:text-gray-500"
            placeholder="BTC,ETH,..."
          />
        </div>
        <button
          type="button"
          onClick={() => setAppliedCsv(assetsDraft.trim() || DEFAULT_ASSETS_CSV)}
          className="h-10 shrink-0 rounded-lg bg-brand-600 px-4 text-sm font-medium text-white shadow-sm hover:bg-brand-700 dark:bg-brand-500 dark:hover:bg-brand-600"
        >
          Load prices
        </button>
      </div>
      {metaCount !== null && !loading && !error ? (
        <p className="text-xs text-gray-500 dark:text-gray-400">
          {metaCount} quotes returned
        </p>
      ) : null}
      <DataTable
        data={rows}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No prices (check assets list or upstream providers)"
      />
    </div>
  );
}
