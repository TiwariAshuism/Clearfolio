"use client";

import {
  wiseBtnDanger,
  wiseBorder,
  wiseRing,
  wiseSmall,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
import { useAuthStore } from "@/store/auth";
import Link from "next/link";
import { useRouter } from "next/navigation";
import React from "react";

const rowLink =
  "block px-4 py-4 text-sm font-semibold transition-colors hover:bg-[rgba(211,242,192,0.35)]";

export default function SettingsPage() {
  const router = useRouter();
  const logout = useAuthStore((s) => s.logout);

  return (
    <div className="space-y-6">
      <div>
        <h1 className={wiseTitle.page}>Account</h1>
        <p className={`mt-1 text-sm ${wiseText.secondary}`}>
          Profile, security, and session.
        </p>
      </div>

      <ul
        className={`divide-y divide-[rgba(14,15,12,0.12)] overflow-hidden rounded-[20px] bg-white ${wiseBorder} ${wiseRing}`}
      >
        <li>
          <Link
            href="/settings/profile"
            className={`${rowLink} ${wiseText.ink}`}
          >
            Profile
          </Link>
        </li>
        <li>
          <Link
            href="/settings/security"
            className={`${rowLink} ${wiseText.ink}`}
          >
            Security
          </Link>
        </li>
        <li>
          <Link href="/support" className={`${rowLink} ${wiseText.ink}`}>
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
        className={wiseBtnDanger}
      >
        Sign out
      </button>

      <p className={wiseSmall}>
        Signed-out sessions return you to the sign-in screen.
      </p>
    </div>
  );
}
