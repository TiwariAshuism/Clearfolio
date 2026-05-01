"use client";

import { use } from "react";
import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface AssetDetails {
  asset: string;
  quantity: string;
  average_buy_price: string;
  current_price: string;
  market_value: string;
  unrealized_gain: string;
}

export default function AssetDetailsPage({ params }: { params: Promise<{ asset: string }> }) {
  const { asset } = use(params);
  const [data, setData] = useState<AssetDetails | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<AssetDetails>(`/api/v1/portfolio/${asset}`);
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
        Asset Details: {asset}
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
              <p className="text-sm text-gray-500">Avg Buy Price</p>
              <p className="text-lg font-medium">{data.average_buy_price}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Current Price</p>
              <p className="text-lg font-medium">{data.current_price}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Market Value</p>
              <p className="text-lg font-medium">{data.market_value}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Unrealized Gain</p>
              <p className="text-lg font-medium">{data.unrealized_gain}</p>
            </div>
          </div>
        ) : null}
      </div>
    </div>
  );
}
