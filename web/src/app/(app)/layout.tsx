"use client";

import AppShell from "@/components/AppShell";
import { useAuthStore } from "@/store/auth";
import { useRouter } from "next/navigation";
import React, { useEffect } from "react";

export default function CustomerAppLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  const token = useAuthStore((s) => s.token);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);

  useEffect(() => {
    if (!hasHydrated) return;
    if (!token) {
      router.replace("/signin");
    }
  }, [hasHydrated, token, router]);

  useEffect(() => {
    const t = setTimeout(() => {
      if (!useAuthStore.getState().hasHydrated) {
        useAuthStore.setState({ hasHydrated: true });
      }
    }, 1000);
    return () => clearTimeout(t);
  }, []);

  if (!hasHydrated) {
    return (
      <div className="flex min-h-dvh items-center justify-center text-zinc-500">
        Loading…
      </div>
    );
  }

  if (!token) {
    return (
      <div className="flex min-h-dvh items-center justify-center text-zinc-500">
        Redirecting…
      </div>
    );
  }

  return <AppShell>{children}</AppShell>;
}
