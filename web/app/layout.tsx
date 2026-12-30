import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "Engo",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en">
      <body className="mx-auto max-w-6xl bg-white p-4 text-neutral-900">
        <nav className="mb-6 flex items-center gap-6 border-b border-neutral-200 pb-3 text-sm">
          <span className="font-semibold">Engo</span>
          <Link href="/priceboard">Priceboard</Link>
          <Link href="/backtest">Backtest</Link>
        </nav>
        {children}
      </body>
    </html>
  );
}
