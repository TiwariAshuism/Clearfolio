"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface PortfolioAsset {
  asset: string;
  quantity: string;
  average_buy_price: string;
  current_price: string;
  market_value: string;
  unrealized_gain: string;
}

export default function OpsPortfolioPage() {
  const [data, setData] = useState<PortfolioAsset[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<PortfolioAsset[]>("/api/v1/portfolio");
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

  const columns = [
    { header: "Asset", render: (a: PortfolioAsset) => a.asset },
    { header: "Quantity", render: (a: PortfolioAsset) => a.quantity },
    { header: "Avg Buy Price", render: (a: PortfolioAsset) => a.average_buy_price },
    { header: "Current Price", render: (a: PortfolioAsset) => a.current_price },
    { header: "Market Value", render: (a: PortfolioAsset) => a.market_value },
    { header: "Unrealized Gain", render: (a: PortfolioAsset) => a.unrealized_gain },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Portfolio Overview
      </h1>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No assets in portfolio"
      />
    </div>
  );
}
