"use client";

import { apiJson } from "@/lib/api/client";
import type { PriceQuotePayload } from "@/lib/api/priceTypes";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState, use } from "react";

export default function SpotPricePage({
  params,
}: {
  params: Promise<{ asset: string }>;
}) {
  const { asset } = use(params);
  const [data, setData] = useState<PriceQuotePayload | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const decoded = decodeURIComponent(asset);
        const res = await apiJson<PriceQuotePayload>(
          `/api/v1/price/${encodeURIComponent(decoded)}`
        );
        if (!cancelled) setData(res);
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
  }, [asset]);

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Spot Price: {decodeURIComponent(asset)}
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p>Loading...</p>
        ) : error ? (
          <p className="text-red-500">{error}</p>
        ) : data ? (
          <div>
            <p className="text-sm text-gray-500">
              Price ({data.currency ?? "INR"})
            </p>
            <p className="text-2xl font-bold">
              ₹{fmtINR(Number(data.price))}
            </p>
            <p className="mt-1 text-xs text-gray-500">
              Source: {data.source ?? "—"}
            </p>
            <p className="mt-2 text-xs text-gray-400">
              Last updated:{" "}
              {data.timestamp
                ? new Date(data.timestamp).toLocaleString()
                : "—"}
            </p>
          </div>
        ) : null}
      </div>
    </div>
  );
}
