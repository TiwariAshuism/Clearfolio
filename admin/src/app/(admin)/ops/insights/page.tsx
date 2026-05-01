"use client";

import { DataTable } from "@/components/shared/DataTable";
import Badge from "@/components/ui/badge/Badge";
import { apiJson } from "@/lib/api/client";
import Link from "next/link";
import React, { useEffect, useState } from "react";

interface Insight {
  id: string;
  type: string;
  title: string;
  content: string;
  is_read: boolean;
  created_at: string;
}

export default function OpsInsightsPage() {
  const [data, setData] = useState<Insight[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const fetchData = async () => {
    try {
      setLoading(true);
      setError(null);
      const res = await apiJson<Insight[]>("/api/v1/insights");
      setData(res);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  const handleMarkRead = async (id: string) => {
    try {
      setActionError(null);
      await apiJson(`/api/v1/insights/${id}/read`, { method: "POST" });
      fetchData();
    } catch (e) {
      setActionError(e instanceof Error ? e.message : "Failed to mark as read");
    }
  };

  const columns = [
    { header: "Type", render: (i: Insight) => i.type },
    { header: "Title", render: (i: Insight) => i.title },
    {
      header: "Status",
      render: (i: Insight) => (
        <Badge color={i.is_read ? "light" : "warning"}>
          {i.is_read ? "Read" : "Unread"}
        </Badge>
      ),
    },
    {
      header: "Created",
      render: (i: Insight) => new Date(i.created_at).toLocaleString(),
    },
    {
      header: "Actions",
      render: (i: Insight) =>
        !i.is_read && (
          <button
            onClick={() => handleMarkRead(i.id)}
            className="text-xs text-brand-500 hover:underline"
          >
            Mark Read
          </button>
        ),
    },
  ];

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-2">
        <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
          Portfolio Insights
        </h1>
        <Link
          href="/ops/insights/health"
          className="text-sm text-brand-600 hover:underline dark:text-brand-400"
        >
          Service health
        </Link>
      </div>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No insights found"
      />
      {actionError ? (
        <div className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600 dark:border-red-900/30 dark:bg-red-900/20 dark:text-red-400">
          {actionError}
        </div>
      ) : null}
    </div>
  );
}
