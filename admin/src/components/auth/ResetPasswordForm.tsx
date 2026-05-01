"use client";

import Button from "@/components/ui/button/Button";
import { apiFailureMessage } from "@/lib/api/formatApiError";
import { resolveGatewayRequestUrl } from "@/lib/api/env";
import { useAuthStore } from "@/store/auth";
import { ChevronLeftIcon, EyeCloseIcon, EyeIcon } from "@/icons";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import React, { useEffect, useState } from "react";

export default function ResetPasswordForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const setSession = useAuthStore((s) => s.setSession);

  const [token, setToken] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const q = searchParams.get("token");
    if (q) {
      setToken(q.trim());
    }
  }, [searchParams]);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const t = token.trim();
    const p = password.trim();
    const c = confirm.trim();
    if (p.length < 4) {
      setError("Password must be at least 4 characters.");
      return;
    }
    if (p !== c) {
      setError("Passwords do not match.");
      return;
    }
    if (!t) {
      setError("Paste the reset token from your admin.");
      return;
    }

    setLoading(true);
    try {
      const res = await fetch(
        resolveGatewayRequestUrl("/api/v1/auth/reset-password"),
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ reset_token: t, password: p }),
        }
      );
      const text = await res.text();
      let body: Record<string, unknown> = {};
      if (text) {
        try {
          body = JSON.parse(text) as Record<string, unknown>;
        } catch {
          body = {};
        }
      }
      if (!res.ok) {
        throw new Error(
          apiFailureMessage(body, res.status, "Could not reset password")
        );
      }

      const accessToken =
        (body.access_token as string | undefined) ??
        ((body.data as Record<string, unknown> | undefined)?.access_token as
          | string
          | undefined);
      const role =
        (body.role as string | undefined) ??
        ((body.data as Record<string, unknown> | undefined)?.role as
          | string
          | undefined);

      if (!accessToken) {
        throw new Error("Missing access_token in response");
      }
      setSession(accessToken, role ?? null);
      router.replace("/ops");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Reset failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex flex-col flex-1 lg:w-1/2 w-full overflow-y-auto no-scrollbar">
      <div className="w-full max-w-md sm:pt-10 mx-auto mb-5">
        <Link
          href="/signin"
          className="inline-flex items-center text-sm text-gray-500 transition-colors hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300"
        >
          <ChevronLeftIcon />
          Back to sign in
        </Link>
      </div>
      <div className="flex flex-col justify-center flex-1 w-full max-w-md mx-auto">
        <div>
          <div className="mb-5 sm:mb-8">
            <h1 className="mb-2 font-semibold text-gray-800 text-title-sm dark:text-white/90 sm:text-title-md">
              Reset password
            </h1>
            <p className="text-sm text-gray-500 dark:text-gray-400">
              Use the one-time token from{" "}
              <strong className="font-medium text-gray-700 dark:text-gray-300">
                Ops → Users → user → Create password reset token
              </strong>
              . You will be signed in after a successful reset.
            </p>
          </div>

          <form onSubmit={onSubmit} className="space-y-5">
            <div>
              <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
                Reset token
              </label>
              <textarea
                value={token}
                onChange={(e) => setToken(e.target.value)}
                rows={3}
                autoComplete="off"
                placeholder="Paste token"
                className="w-full rounded-lg border border-gray-200 px-4 py-2 text-sm font-mono shadow-theme-xs dark:border-gray-800 dark:bg-gray-900 dark:text-white"
              />
            </div>

            <div>
              <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
                New password
              </label>
              <div className="relative">
                <input
                  type={showPassword ? "text" : "password"}
                  autoComplete="new-password"
                  minLength={4}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="h-11 w-full rounded-lg border border-gray-200 px-4 py-2 text-sm shadow-theme-xs dark:border-gray-800 dark:bg-gray-900 dark:text-white"
                  placeholder="At least 4 characters (e.g. test)"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute z-30 -translate-y-1/2 cursor-pointer right-4 top-1/2"
                  aria-label={showPassword ? "Hide password" : "Show password"}
                >
                  {showPassword ? (
                    <EyeIcon className="fill-gray-500 dark:fill-gray-400" />
                  ) : (
                    <EyeCloseIcon className="fill-gray-500 dark:fill-gray-400" />
                  )}
                </button>
              </div>
            </div>

            <div>
              <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
                Confirm password
              </label>
              <input
                type={showPassword ? "text" : "password"}
                autoComplete="new-password"
                minLength={4}
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                className="h-11 w-full rounded-lg border border-gray-200 px-4 py-2 text-sm shadow-theme-xs dark:border-gray-800 dark:bg-gray-900 dark:text-white"
              />
            </div>

            {error ? (
              <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
            ) : null}

            <Button
              type="submit"
              className="w-full"
              size="sm"
              disabled={loading}
            >
              {loading ? "Updating…" : "Set password & sign in"}
            </Button>
          </form>
        </div>
      </div>
    </div>
  );
}
