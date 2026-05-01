"use client";

import { use } from "react";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface Price {
  asset: string;
  price: string;
  timestamp: string;
}

export default function SpotPricePage({ params }: { params: Promise<{ asset: string }> }) {
  const { asset } = use(params);
  const [data, setData] = useState<Price | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<Price>(`/api/v1/price/${asset}`);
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
        Spot Price: {asset}
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p>Loading...</p>
        ) : error ? (
          <p className="text-red-500">{error}</p>
        ) : data ? (
          <div>
            <p className="text-sm text-gray-500">Current Price (INR)</p>
            <p className="text-2xl font-bold">{data.price}</p>
            <p className="mt-2 text-xs text-gray-400">Last updated: {new Date(data.timestamp).toLocaleString()}</p>
          </div>
        ) : null}
      </div>
    </div>
  );
}
