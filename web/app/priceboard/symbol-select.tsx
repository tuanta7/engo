"use client";

import { useRouter } from "next/navigation";

export function SymbolSelect({
  symbols,
  value,
}: {
  symbols: string[];
  value: string;
}) {
  const router = useRouter();

  return (
    <select
      aria-label="Symbol"
      className="field"
      value={value}
      onChange={(event) =>
        router.push(`/priceboard?${new URLSearchParams({ symbol: event.target.value })}`)
      }
    >
      {symbols.map((symbol) => (
        <option key={symbol}>{symbol}</option>
      ))}
    </select>
  );
}
