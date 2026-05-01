"use client";

import { DataTable } from "@/components/shared/DataTable";
import { Pagination } from "@/components/shared/Pagination";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

export default function OpsAuditLogsPage() {
  const [data, setData] = useState<any[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [limit] = useState(50);
  const [offset, setOffset] = useState(0);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        setError(null);
        const res = await apiJson<any[]>(
          `/api/v1/admin/audit-logs?limit=${limit}&offset=${offset}`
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
  }, [limit, offset]);

  const columns = [
    { header: "TS", render: (r: any) => new Date(r.ts).toLocaleString() },
    { header: "Method", render: (r: any) => r.method },
    { header: "Path", render: (r: any) => r.path },
    { header: "Status", render: (r: any) => r.status },
    { header: "Latency (ms)", render: (r: any) => r.latency_ms },
    { header: "Actor", render: (r: any) => `${r.actor_role || ""}#${r.actor_user_id}` },
    { header: "Act-as", render: (r: any) => r.act_as_user || "-" },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Central Admin Audit Logs
      </h1>
      <div className="space-y-0">
        <DataTable
          data={data}
          columns={columns}
          loading={loading}
          error={error}
          emptyMessage="No audit logs (ensure AUDIT_LOG_DB_URL is set on gateway)"
        />
        <Pagination
          limit={limit}
          offset={offset}
          onPageChange={setOffset}
          hasMore={(data?.length || 0) === limit}
        />
      </div>
    </div>
  );
}
