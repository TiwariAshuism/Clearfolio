"use client";
import Button from "@/components/ui/button/Button";
import { useAuthStore } from "@/store/auth";
import { apiFailureMessage } from "@/lib/api/formatApiError";
import { resolveGatewayRequestUrl } from "@/lib/api/env";
import { ChevronLeftIcon, EyeCloseIcon, EyeIcon } from "@/icons";
import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useState } from "react";

export default function SignInForm() {
  const router = useRouter();
  const setSession = useAuthStore((s) => s.setSession);
  const [showPassword, setShowPassword] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  function extractErrorMessage(raw: unknown): string {
    if (raw instanceof Error) return raw.message;
    if (typeof raw === "string") return raw;
    if (raw && typeof raw === "object") {
      const anyRaw = raw as any;
      if (typeof anyRaw.message === "string") return anyRaw.message;
      if (typeof anyRaw.error === "string") return anyRaw.error;
      if (anyRaw.error && typeof anyRaw.error === "object") {
        if (typeof anyRaw.error.message === "string") return anyRaw.error.message;
      }
      try {
        return JSON.stringify(raw);
      } catch {
        return "Login failed";
      }
    }
    return "Login failed";
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await fetch(resolveGatewayRequestUrl("/api/v1/auth/login"), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          email: email.trim(),
          password: password.trim(),
        }),
      });
      const text = await res.text();
      let body: any = {};
      if (text) {
        try {
          body = JSON.parse(text) as any;
        } catch {
          body = {};
        }
      }
      if (!res.ok) {
        throw new Error(
          apiFailureMessage(body as Record<string, unknown>, res.status, "Login failed")
        );
      }

      // gofr responses may wrap payload as `{ data: {...}, error: ... }`.
      const accessToken: string | undefined =
        body?.access_token ?? body?.data?.access_token;
      const role: string | null | undefined = body?.role ?? body?.data?.role;

      if (!accessToken) {
        throw new Error("Missing access_token in response");
      }
      setSession(accessToken, role ?? null);
      router.push("/ops");
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex flex-col flex-1 lg:w-1/2 w-full">
      <div className="w-full max-w-md sm:pt-10 mx-auto mb-5">
        <Link
          href="/ops"
          className="inline-flex items-center text-sm text-gray-500 transition-colors hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300"
        >
          <ChevronLeftIcon />
          Back to ops
        </Link>
      </div>
      <div className="flex flex-col justify-center flex-1 w-full max-w-md mx-auto">
        <div>
          <div className="mb-5 sm:mb-8">
            <h1 className="mb-2 font-semibold text-gray-800 text-title-sm dark:text-white/90 sm:text-title-md">
              Sign In
            </h1>
            <p className="text-sm text-gray-500 dark:text-gray-400">
              Uses API gateway — point env at your gateway URL (see{" "}
              <code className="text-xs">.env.example</code>).
            </p>
          </div>
          <form onSubmit={onSubmit} className="space-y-5">
            <div>
              <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
                Email
              </label>
              <input
                type="email"
                autoComplete="username"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="h-11 w-full rounded-lg border border-gray-200 px-4 py-2 text-sm shadow-theme-xs dark:border-gray-800 dark:bg-gray-900 dark:text-white"
                placeholder="you@example.com"
              />
            </div>
            <div>
              <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
                Password
              </label>
              <div className="relative">
                <input
                  type={showPassword ? "text" : "password"}
                  autoComplete="current-password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="h-11 w-full rounded-lg border border-gray-200 px-4 py-2 text-sm shadow-theme-xs dark:border-gray-800 dark:bg-gray-900 dark:text-white"
                  placeholder="Password"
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
            {error ? (
              <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
            ) : null}
            <Button
              type="submit"
              className="w-full"
              size="sm"
              disabled={loading}
            >
              {loading ? "Signing in…" : "Sign in"}
            </Button>
          </form>
          <div className="mt-5 space-y-2">
            <p className="text-sm text-gray-600 dark:text-gray-400">
              <Link
                href="/reset-password"
                className="text-brand-600 hover:underline dark:text-brand-400"
              >
                Forgot password?
              </Link>{" "}
              — use a reset token from Ops → Users (admin action).
            </p>
            <p className="text-sm text-gray-600 dark:text-gray-400">
              Need an account?{" "}
              <Link
                href="/signup"
                className="text-brand-600 hover:underline dark:text-brand-400"
              >
                Register
              </Link>
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
