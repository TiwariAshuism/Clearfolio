"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface RealizedGain {
  asset: string;
  sell_timestamp: string;
  buy_timestamp: string;
  quantity: string;
  sell_value: string;
  buy_value: string;
  fee: string;
  gain: string;
  tax: string;
  tds: string;
}

export default function TaxRealizedPage() {
  const [data, setData] = useState<RealizedGain[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<{ items: any[] }>("/api/v1/tax/realized");
        if (!cancelled) {
          setData(
            res.items.map((i) => ({
              asset: i.Asset,
              quantity: i.MatchedQtyText,
              buy_value: (i.CostPaise / 100).toFixed(2),
              sell_value: (i.ProceedsPaise / 100).toFixed(2),
              fee: (i.FeePaise / 100).toFixed(2),
              gain: (i.ProfitPaise / 100).toFixed(2),
              tax: (i.TaxPaise / 100).toFixed(2),
              tds: (i.TDSPaise / 100).toFixed(2),
              sell_timestamp: i.SellOccurredAt,
              buy_timestamp: i.BuyOccurredAt,
            }))
          );
        }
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
    { header: "Asset", render: (g: RealizedGain) => g.asset },
    { header: "Quantity", render: (g: RealizedGain) => g.quantity },
    { header: "Buy Value (₹)", render: (g: RealizedGain) => g.buy_value },
    { header: "Sell Value (₹)", render: (g: RealizedGain) => g.sell_value },
    { header: "Fee (₹)", render: (g: RealizedGain) => g.fee },
    { header: "Gain (₹)", render: (g: RealizedGain) => g.gain },
    { header: "Tax 30% (₹)", render: (g: RealizedGain) => g.tax },
    { header: "TDS (₹)", render: (g: RealizedGain) => g.tds },
    { header: "Sell Time", render: (g: RealizedGain) => new Date(g.sell_timestamp).toLocaleString() },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Realized Gains
      </h1>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
      />
    </div>
  );
}
