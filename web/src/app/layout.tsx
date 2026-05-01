import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Crypto",
  description: "Portfolio, tax, and account — customer app",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body className="min-h-dvh">{children}</body>
    </html>
  );
}
