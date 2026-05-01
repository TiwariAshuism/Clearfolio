"use client";

import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

export default function PriceHealthPage() {
  const [data, setData] = useState<{ status: string } | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<{ status: string }>("/api/v1/price/health");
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
  }, []);

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Price Service Health
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p>Loading...</p>
        ) : error ? (
          <p className="text-red-500">{error}</p>
        ) : (
          <p>
            Status:{" "}
            <span
              className={
                data?.status?.toLowerCase() === "ok"
                  ? "text-green-500"
                  : "text-red-500"
              }
            >
              {data?.status}
            </span>
          </p>
        )}
      </div>
    </div>
  );
}
