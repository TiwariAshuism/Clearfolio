"use client";

import Button from "@/components/ui/button/Button";
import { apiJson } from "@/lib/api/client";
import { apiBaseURL } from "@/lib/api/env";
import { useAuthStore } from "@/store/auth";
import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useEffect, useState } from "react";

export default function OpsLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  const token = useAuthStore((s) => s.token);
  const role = useAuthStore((s) => s.role);
  const actAsUser = useAuthStore((s) => s.actAsUser);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);
  const setActAsUser = useAuthStore((s) => s.setActAsUser);
  const logout = useAuthStore((s) => s.logout);
  const [draftActAs, setDraftActAs] = useState(actAsUser);
  const [ready, setReady] = useState(false);
  const [pinging, setPinging] = useState(false);
  const [pingResult, setPingResult] = useState<string | null>(null);

  useEffect(() => {
    setDraftActAs(actAsUser);
  }, [actAsUser]);

  useEffect(() => {
    // Avoid redirecting before persisted auth hydrates from sessionStorage.
    if (!hasHydrated) return;
    if (!token) {
      router.replace("/signin");
      return;
    }
    setReady(true);
  }, [token, hasHydrated, router]);

  if (!hasHydrated || !token || !ready) {
    return (
      <div className="rounded-lg border border-gray-200 bg-white p-6 text-sm text-gray-600 dark:border-gray-800 dark:bg-gray-900 dark:text-gray-300">
        Checking session…
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end gap-3 rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
        <div>
          <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
            Gateway session
          </p>
          <p className="text-sm text-gray-800 dark:text-white">
            Role: <strong>{role ?? "unknown"}</strong>
          </p>
          <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Base URL: <code className="text-[11px]">{apiBaseURL()}</code>
            {process.env.NEXT_PUBLIC_DEV_GATEWAY_PROXY === "1" ? (
              <>
                {" "}
                · proxied via{" "}
                <code className="text-[11px]">/api/dev-gateway</code> (logs in
                dev terminal)
              </>
            ) : null}
          </p>
        </div>
        <div className="flex flex-1 flex-wrap items-end gap-2 min-w-[200px]">
          <div className="flex-1">
            <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
              X-Act-As-User (admins only)
            </label>
            <input
              value={draftActAs}
              onChange={(e) => setDraftActAs(e.target.value)}
              placeholder="user id or email"
              className="h-10 w-full rounded-lg border border-gray-200 bg-white px-3 text-sm text-gray-900 placeholder:text-gray-400 dark:border-gray-700 dark:bg-gray-950 dark:text-white dark:placeholder:text-gray-500"
            />
          </div>
          <Button
            size="sm"
            variant="outline"
            type="button"
            onClick={() => setActAsUser(draftActAs)}
          >
            Apply
          </Button>
        </div>
        <div className="flex flex-col gap-2">
          <Button
            size="sm"
            variant="outline"
            type="button"
            disabled={pinging}
            onClick={async () => {
              try {
                setPinging(true);
                setPingResult(null);
                await apiJson("/api/v1/price/health");
                setPingResult("Gateway OK (GET /api/v1/price/health)");
              } catch (e) {
                setPingResult(
                  e instanceof Error ? e.message : "Gateway check failed"
                );
              } finally {
                setPinging(false);
              }
            }}
          >
            {pinging ? "Checking…" : "Test gateway"}
          </Button>
          {pingResult ? (
            <p className="max-w-[280px] text-xs text-gray-600 dark:text-gray-400">
              {pingResult}
            </p>
          ) : null}
        </div>
        <div className="flex gap-2">
          <Link
            href="/ops"
            className="text-sm text-brand-600 hover:underline dark:text-brand-400"
          >
            Ops home
          </Link>
          <button
            type="button"
            className="text-sm text-red-600 hover:underline dark:text-red-400"
            onClick={() => {
              logout();
              router.replace("/signin");
            }}
          >
            Log out
          </button>
        </div>
      </div>
      {/* Remount ops routes when act-as changes so lists/tables refetch */}
      <div key={`act-as:${actAsUser}`}>{children}</div>
    </div>
  );
}
