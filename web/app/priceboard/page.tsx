import { Suspense } from "react";
import { CandleChart } from "./candle-chart";
import { getCandles, getSymbols } from "./api";
import { SymbolSelect } from "./symbol-select";

async function Priceboard({
  searchParams,
}: Pick<PageProps<"/priceboard">, "searchParams">) {
  const [params, symbols] = await Promise.all([searchParams, getSymbols()]);
  const symbol = symbols.find((s) => s === params.symbol) ?? symbols[0];
  if (!symbol) {
    return <p>No symbols</p>;
  }

  const candles = await getCandles(symbol);
  return (
    <>
      <SymbolSelect symbols={symbols} value={symbol} />
      <CandleChart key={symbol} candles={candles} />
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
