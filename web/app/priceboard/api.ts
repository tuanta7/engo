export type Candle = {
  openTime: string;
  o: number;
  h: number;
  l: number;
  c: number;
  v: number;
};

const baseURL = process.env.PRICEBOARD_URL ?? "http://localhost:8080";

async function get<T>(path: string): Promise<T> {
  const response = await fetch(new URL(path, baseURL));
  if (!response.ok) {
    throw new Error(`priceboard ${path}: ${response.status}`);
  }
  return response.json();
}

export function getSymbols() {
  return get<string[]>("/api/symbols");
}

export function getCandles(symbol: string) {
  return get<Candle[]>(`/api/ohlc?${new URLSearchParams({ symbol })}`);
}
