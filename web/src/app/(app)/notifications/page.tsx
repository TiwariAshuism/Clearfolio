"use client";

import { apiFetch, apiJson } from "@/lib/api/client";
import {
  wiseBtnGhost,
  wiseCardSm,
  wiseLink,
  wiseSmall,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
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
        <h1 className={wiseTitle.page}>Inbox</h1>
        <p className={`mt-1 text-sm ${wiseText.secondary}`}>
          Alerts and messages for your account.
        </p>
      </div>

      {error ? (
        <p className={`text-sm font-semibold ${wiseText.danger}`}>{error}</p>
      ) : null}

      <ul className="space-y-2">
        {(items ?? []).map((n) => (
          <li key={n.id} className={`${wiseCardSm} p-4`}>
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div>
                <p className={`font-semibold ${wiseText.ink}`}>{n.title}</p>
                <p className={`mt-1 text-sm ${wiseText.secondary}`}>{n.body}</p>
                <p className={`mt-2 ${wiseSmall}`}>
                  {n.type} · {n.status} ·{" "}
                  {new Date(n.created_at).toLocaleString()}
                </p>
              </div>
              <button
                type="button"
                onClick={() => void markOpen(n.id)}
                className={`${wiseBtnGhost} shrink-0 border border-[rgba(14,15,12,0.12)] bg-white text-xs`}
              >
                Mark read
              </button>
            </div>
          </li>
        ))}
      </ul>

      {(items ?? []).length === 0 && !error ? (
        <p className={`py-8 text-center text-sm ${wiseText.muted}`}>
          No notifications yet.
        </p>
      ) : null}

      <p className={wiseSmall}>
        Portfolio insights may also appear under{" "}
        <Link href="/dashboard" className={wiseLink}>
          Home
        </Link>
        .
      </p>
    </div>
  );
}
