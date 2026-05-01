import ResetPasswordForm from "@/components/auth/ResetPasswordForm";
import { Metadata } from "next";
import React, { Suspense } from "react";

export const metadata: Metadata = {
  title: "Reset password | Crypto Ops",
  description: "Set a new password using an admin-issued reset token.",
};

function ResetFallback() {
  return (
    <div className="flex flex-1 items-center justify-center p-8 text-sm text-gray-500 dark:text-gray-400">
      Loading…
    </div>
  );
}

export default function ResetPasswordPage() {
  return (
    <Suspense fallback={<ResetFallback />}>
      <ResetPasswordForm />
    </Suspense>
  );
}
