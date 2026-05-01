"use client";

import { apiFetch, apiJson } from "@/lib/api/client";
import Link from "next/link";
import React, { useCallback, useEffect, useState } from "react";

type NotificationRow = {
  id: string;
  title: string;
  body: string;
  type: string;
  status: string;
  created_at: string;
};

export default function NotificationsPage() {
  const [items, setItems] = useState<NotificationRow[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const res = await apiJson<{ items: NotificationRow[] }>(
        "/api/v1/notifications?limit=50"
      );
      setItems(res.items ?? []);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load");
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function markOpen(id: string) {
    try {
      const res = await apiFetch(`/api/v1/notifications/${id}/open`, {
        method: "POST",
      });
      if (!res.ok) throw new Error("Mark read failed");
      await load();
    } catch {
      /* ignore */
    }
  }

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-900">Inbox</h1>
        <p className="mt-1 text-sm text-zinc-500">
          Alerts and messages for your account.
        </p>
      </div>

      {error ? <p className="text-sm text-red-600">{error}</p> : null}

      <ul className="space-y-2">
        {(items ?? []).map((n) => (
          <li
            key={n.id}
            className="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm"
          >
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div>
                <p className="font-medium text-zinc-900">{n.title}</p>
                <p className="mt-1 text-sm text-zinc-600">{n.body}</p>
                <p className="mt-2 text-xs text-zinc-400">
                  {n.type} · {n.status} ·{" "}
                  {new Date(n.created_at).toLocaleString()}
                </p>
              </div>
              <button
                type="button"
                onClick={() => void markOpen(n.id)}
                className="shrink-0 rounded-lg border border-zinc-200 px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-50"
              >
                Mark read
              </button>
            </div>
          </li>
        ))}
      </ul>

      {(items ?? []).length === 0 && !error ? (
        <p className="text-center text-sm text-zinc-500 py-8">
          No notifications yet.
        </p>
      ) : null}

      <p className="text-xs text-zinc-500">
        Portfolio insights may also appear under{" "}
        <Link href="/dashboard" className="text-blue-600">
          Home
        </Link>
        .
      </p>
    </div>
  );
}
