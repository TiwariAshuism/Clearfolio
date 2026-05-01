"use client";

import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

type InsightsHealth = {
  status: string;
  checks?: Record<string, string>;
};

export default function InsightsHealthPage() {
  const [data, setData] = useState<InsightsHealth | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<InsightsHealth>("/api/v1/insights/health");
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
        Insights Service Health
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p>Loading...</p>
        ) : error ? (
          <p className="text-red-500">{error}</p>
        ) : (
          <div>
            <p>
              Status:{" "}
              <span
                className={
                  data?.status === "UP" ? "text-green-500" : "text-red-500"
                }
              >
                {data?.status}
              </span>
            </p>
            {data?.checks && (
              <ul className="mt-2 list-disc pl-5">
                {Object.entries(data.checks).map(([name, status]) => (
                  <li key={name}>
                    {name}: {status}
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </div>
    </div>
  );
}

