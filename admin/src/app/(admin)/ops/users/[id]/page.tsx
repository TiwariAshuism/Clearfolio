"use client";

import Badge from "@/components/ui/badge/Badge";
import Button from "@/components/ui/button/Button";
import { apiJson } from "@/lib/api/client";
import Link from "next/link";
import { use } from "react";
import React, { useEffect, useMemo, useState } from "react";

interface UserSummary {
  id: number;
  email: string;
  role: string;
  created_at: string;
  is_suspended: boolean;
  suspended_at?: string | null;
  suspended_reason?: string | null;
}

type ActionResponse = { message: string };

type InviteResponse = { invite_token: string; expires_at: string };
type ResetResponse = { reset_token: string; expires_at: string };

export default function OpsUserDetailsPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const userID = useMemo(() => String(id), [id]);

  const [data, setData] = useState<UserSummary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [suspendReason, setSuspendReason] = useState("");
  const [actionLoading, setActionLoading] = useState(false);
  const [actionResult, setActionResult] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const [inviteToken, setInviteToken] = useState<InviteResponse | null>(null);
  const [resetToken, setResetToken] = useState<ResetResponse | null>(null);

  const [directPw, setDirectPw] = useState("");
  const [directPwConfirm, setDirectPwConfirm] = useState("");

  const refresh = async () => {
    try {
      setLoading(true);
      setError(null);
      const res = await apiJson<UserSummary>(`/api/v1/admin/users/${userID}`);
      setData(res);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    refresh();
  }, [userID]);

  const setSuspended = async (suspended: boolean) => {
    try {
      setActionLoading(true);
      setActionError(null);
      setActionResult(null);
      setInviteToken(null);
      setResetToken(null);

      const payload = suspended
        ? { suspended: true, reason: suspendReason.trim() }
        : { suspended: false };

      const res = await apiJson<ActionResponse>(
        `/api/v1/admin/users/${userID}/suspension`,
        { method: "PATCH", body: JSON.stringify(payload) }
      );
      setActionResult(res.message);
      await refresh();
    } catch (e) {
      setActionError(e instanceof Error ? e.message : "Action failed");
    } finally {
      setActionLoading(false);
    }
  };

  const createInvite = async () => {
    try {
      setActionLoading(true);
      setActionError(null);
      setActionResult(null);
      setInviteToken(null);
      setResetToken(null);

      const res = await apiJson<InviteResponse>(
        `/api/v1/admin/users/${userID}/invite`,
        { method: "POST" }
      );
      setInviteToken(res);
      setActionResult("Invite token created");
    } catch (e) {
      setActionError(e instanceof Error ? e.message : "Action failed");
    } finally {
      setActionLoading(false);
    }
  };

  const createPasswordReset = async () => {
    try {
      setActionLoading(true);
      setActionError(null);
      setActionResult(null);
      setInviteToken(null);
      setResetToken(null);

      const res = await apiJson<ResetResponse>(
        `/api/v1/admin/users/${userID}/password-reset`,
        { method: "POST" }
      );
      setResetToken(res);
      setActionResult("Password reset token created");
    } catch (e) {
      setActionError(e instanceof Error ? e.message : "Action failed");
    } finally {
      setActionLoading(false);
    }
  };

  const setUserPasswordDirect = async () => {
    const p = directPw.trim();
    const c = directPwConfirm.trim();
    if (p.length < 4) {
      setActionError("Password must be at least 4 characters.");
      return;
    }
    if (p !== c) {
      setActionError("Password confirmation does not match.");
      return;
    }
    try {
      setActionLoading(true);
      setActionError(null);
      setActionResult(null);
      setInviteToken(null);
      setResetToken(null);

      const res = await apiJson<ActionResponse>(
        `/api/v1/admin/users/${userID}/password`,
        {
          method: "PATCH",
          body: JSON.stringify({ password: p }),
        }
      );
      setActionResult(res.message ?? "Password updated for this user");
      setDirectPw("");
      setDirectPwConfirm("");
    } catch (e) {
      setActionError(e instanceof Error ? e.message : "Action failed");
    } finally {
      setActionLoading(false);
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-2">
        <div>
          <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
            User {userID}
          </h1>
          <Link
            href="/ops/users"
            className="text-sm text-brand-600 hover:underline dark:text-brand-400"
          >
            Back to users
          </Link>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={refresh}
          disabled={loading}
        >
          Refresh
        </Button>
      </div>

      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        {loading ? (
          <p className="text-sm text-gray-600 dark:text-gray-400">Loading…</p>
        ) : error ? (
          <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
        ) : data ? (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
                Email
              </p>
              <p className="text-sm text-gray-900 dark:text-white">
                {data.email}
              </p>
            </div>
            <div>
              <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
                Role
              </p>
              <div className="mt-1">
                <Badge color={data.role === "admin" ? "success" : "light"}>
                  {data.role}
                </Badge>
              </div>
            </div>
            <div>
              <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
                Suspension
              </p>
              <div className="mt-1">
                <Badge color={data.is_suspended ? "warning" : "success"}>
                  {data.is_suspended ? "Suspended" : "Active"}
                </Badge>
              </div>
              {data.is_suspended ? (
                <p className="mt-2 text-xs text-gray-600 dark:text-gray-400">
                  {data.suspended_reason || "No reason provided"}
                </p>
              ) : null}
            </div>
            <div>
              <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
                Created
              </p>
              <p className="text-sm text-gray-900 dark:text-white">
                {new Date(data.created_at).toLocaleString()}
              </p>
            </div>
          </div>
        ) : null}
      </div>

      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <h2 className="mb-3 text-md font-medium text-gray-900 dark:text-white">
          Admin actions
        </h2>

        <div className="grid grid-cols-1 gap-3">
          <div>
            <label className="mb-1 block text-sm text-gray-700 dark:text-gray-300">
              Suspension reason (when suspending)
            </label>
            <input
              value={suspendReason}
              onChange={(e) => setSuspendReason(e.target.value)}
              placeholder="optional"
              className="w-full rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
            />
          </div>

          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              disabled={actionLoading}
              onClick={() => setSuspended(true)}
            >
              Suspend
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionLoading}
              onClick={() => setSuspended(false)}
            >
              Unsuspend
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionLoading}
              onClick={createInvite}
            >
              Create invite token
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionLoading}
              onClick={createPasswordReset}
            >
              Create password reset token
            </Button>
          </div>

          <div className="rounded-lg border border-dashed border-gray-300 p-4 dark:border-gray-600">
            <h3 className="mb-1 text-sm font-medium text-gray-900 dark:text-white">
              Set password for this user
            </h3>
            <p className="mb-3 text-xs text-gray-500 dark:text-gray-400">
              Updates their login password immediately (they sign in with this
              password). Clears any pending password-reset token.
            </p>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <div>
                <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
                  New password
                </label>
                <input
                  type="password"
                  autoComplete="new-password"
                  value={directPw}
                  onChange={(e) => setDirectPw(e.target.value)}
                  minLength={4}
                  className="w-full rounded-lg border border-gray-200 p-2 text-sm dark:border-gray-700 dark:bg-gray-800"
                />
              </div>
              <div>
                <label className="mb-1 block text-xs text-gray-600 dark:text-gray-400">
                  Confirm
                </label>
                <input
                  type="password"
                  autoComplete="new-password"
                  value={directPwConfirm}
                  onChange={(e) => setDirectPwConfirm(e.target.value)}
                  minLength={4}
                  className="w-full rounded-lg border border-gray-200 p-2 text-sm dark:border-gray-700 dark:bg-gray-800"
                />
              </div>
            </div>
            <Button
              type="button"
              className="mt-3"
              variant="outline"
              disabled={
                actionLoading ||
                directPw.trim().length < 4 ||
                directPw.trim() !== directPwConfirm.trim()
              }
              onClick={setUserPasswordDirect}
            >
              Save new password
            </Button>
          </div>

          {actionError ? (
            <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600 dark:border-red-900/30 dark:bg-red-900/20 dark:text-red-400">
              {actionError}
            </div>
          ) : null}
          {actionResult ? (
            <div className="rounded-lg border border-gray-200 bg-gray-50 p-3 text-sm text-gray-700 dark:border-white/[0.05] dark:bg-white/[0.03] dark:text-gray-300">
              {actionResult}
            </div>
          ) : null}

          {inviteToken ? (
            <div className="rounded-lg border border-gray-200 bg-white p-3 text-sm dark:border-white/[0.05] dark:bg-white/[0.03]">
              <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
                Invite token (copy once)
              </p>
              <p className="mt-1 break-all font-mono text-xs text-gray-900 dark:text-white">
                {inviteToken.invite_token}
              </p>
              <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Expires: {new Date(inviteToken.expires_at).toLocaleString()}
              </p>
            </div>
          ) : null}

          {resetToken ? (
            <div className="rounded-lg border border-gray-200 bg-white p-3 text-sm dark:border-white/[0.05] dark:bg-white/[0.03]">
              <p className="text-xs uppercase text-gray-500 dark:text-gray-400">
                Reset token (copy once)
              </p>
              <p className="mt-1 break-all font-mono text-xs text-gray-900 dark:text-white">
                {resetToken.reset_token}
              </p>
              <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Expires: {new Date(resetToken.expires_at).toLocaleString()}
              </p>
              <p className="mt-2">
                <Link
                  href={`/reset-password?token=${encodeURIComponent(resetToken.reset_token)}`}
                  className="text-sm text-brand-600 hover:underline dark:text-brand-400"
                >
                  Open reset password form (prefilled token)
                </Link>
              </p>
            </div>
          ) : null}
        </div>
      </div>
    </div>
  );
}

