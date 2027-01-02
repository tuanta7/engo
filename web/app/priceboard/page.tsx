import { Suspense } from "react";
import { getSymbols } from "../api";
import { OHLCChart } from "./ohlc-chart";
import { SymbolSelect } from "./symbol-select";

async function Priceboard({
  searchParams,
}: Pick<PageProps<"/priceboard">, "searchParams">) {
  const [params, symbols] = await Promise.all([searchParams, getSymbols()]);
  const symbol = symbols.find((s) => s === params.symbol) ?? symbols[0];
  if (!symbol) {
    return <p>No symbols</p>;
  }

  return (
    <>
      <SymbolSelect symbols={symbols} value={symbol} />
      <OHLCChart key={symbol} symbol={symbol} />
    </>
  );
}

export default function Page({ searchParams }: PageProps<"/priceboard">) {
  return (
    <main>
      <Suspense fallback={<p>Loading...</p>}>
        <Priceboard searchParams={searchParams} />
      </Suspense>
    </main>
  );
}
