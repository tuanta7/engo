import type { IndicatorSpec } from "./backtest/types";
import { connection } from "next/server";

const apiURL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8000";

async function get<T>(path: string): Promise<T> {
  await connection(); // the API is only reachable at request time
  const response = await fetch(`${apiURL}${path}`);
  if (!response.ok) {
    throw new Error(`${path}: ${response.status}`);
  }
  return response.json();
}

export function getSymbols() {
  return get<string[]>("/api/symbols");
}

export function getIndicatorSpecs() {
  return get<IndicatorSpec[]>("/api/indicators");
}
