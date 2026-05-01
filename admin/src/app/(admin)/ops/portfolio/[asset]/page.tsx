"use client";

import { apiJson } from "@/lib/api/client";
import type { PortfolioAssetPayload } from "@/lib/api/portfolioTypes";
import { fmtINR } from "@/lib/format/inr";
import { use, useEffect, useState } from "react";

export default function AssetDetailsPage({
  params,
}: {
  params: Promise<{ asset: string }>;
}) {
  const { asset } = use(params);
  const [data, setData] = useState<PortfolioAssetPayload | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const decoded = decodeURIComponent(asset);
        const res = await apiJson<PortfolioAssetPayload>(
          `/api/v1/portfolio/${encodeURIComponent(decoded)}`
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
        Asset Details: {decodeURIComponent(asset)}
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p>Loading...</p>
        ) : error ? (
          <p className="text-red-500">{error}</p>
        ) : data ? (
          <div className="grid grid-cols-2 gap-4">
            <div>
              <p className="text-sm text-gray-500">Quantity</p>
              <p className="text-lg font-medium">{data.quantity}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Avg buy (INR)</p>
              <p className="text-lg font-medium">
                ₹{fmtINR(data.avg_price_inr)}
              </p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Current price (INR)</p>
              <p className="text-lg font-medium">
                ₹{fmtINR(data.current_price_inr)}
              </p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Value (INR)</p>
              <p className="text-lg font-medium">₹{fmtINR(data.value_inr)}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Unrealized P/L (INR)</p>
              <p className="text-lg font-medium">
                ₹{fmtINR(data.unrealized_pnl_inr)} (
                {Number.isFinite(data.unrealized_pnl_pct)
                  ? `${data.unrealized_pnl_pct.toFixed(1)}%`
                  : "—"}
                )
              </p>
            </div>
          </div>
        ) : null}
      </div>
    </div>
  );
}
