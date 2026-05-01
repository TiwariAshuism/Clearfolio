"use client";

import Link from "next/link";
import React from "react";
import { useAuthStore } from "@/store/auth";
import { useRouter } from "next/navigation";

export default function SettingsPage() {
  const router = useRouter();
  const logout = useAuthStore((s) => s.logout);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-900">Account</h1>
        <p className="mt-1 text-sm text-zinc-500">
          Profile, security, and session.
        </p>
      </div>

      <ul className="divide-y divide-zinc-200 rounded-xl border border-zinc-200 bg-white">
        <li>
          <Link
            href="/settings/profile"
            className="block px-4 py-4 text-sm font-medium text-zinc-900 hover:bg-zinc-50"
          >
            Profile
          </Link>
        </li>
        <li>
          <Link
            href="/settings/security"
            className="block px-4 py-4 text-sm font-medium text-zinc-900 hover:bg-zinc-50"
          >
            Security
          </Link>
        </li>
        <li>
          <Link
            href="/support"
            className="block px-4 py-4 text-sm font-medium text-zinc-900 hover:bg-zinc-50"
          >
            Help &amp; data export
          </Link>
        </li>
      </ul>

      <button
        type="button"
        onClick={() => {
          logout();
          router.replace("/signin");
        }}
        className="rounded-lg border border-red-200 bg-white px-4 py-2 text-sm font-medium text-red-700 hover:bg-red-50"
      >
        Sign out
      </button>
    </div>
  );
}
