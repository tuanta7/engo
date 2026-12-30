import { Suspense } from "react";
import { getIndicatorSpecs, getSymbols } from "../api";
import { Backtest } from "./backtest";

async function BacktestLoader() {
  const [symbols, specs] = await Promise.all([
    getSymbols(),
    getIndicatorSpecs(),
  ]);
  return <Backtest symbols={symbols} specs={specs} />;
}

export default function Page() {
  return (
    <main>
      <Suspense fallback={<p>Loading...</p>}>
        <BacktestLoader />
      </Suspense>
    </main>
  );
}
