import type { IndicatorSpec } from "./backtest/types";
import { connection } from "next/server";

const priceboardURL = process.env.PRICEBOARD_URL ?? "http://localhost:8080";
const backtesterURL = process.env.BACKTESTER_URL ?? "http://localhost:8090";

async function get<T>(url: string): Promise<T> {
  await connection(); // the services are only reachable at request time
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`${url}: ${response.status}`);
  }
  return response.json();
}

export function getSymbols() {
  return get<string[]>(`${priceboardURL}/api/symbols`);
}

export function getIndicatorSpecs() {
  return get<IndicatorSpec[]>(
    `${backtesterURL}/api/indicators`,
  );
}
