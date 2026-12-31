"use client";

import { useState, type FormEvent } from "react";
import { BacktestReport } from "./backtest-report";
import { StrategyEditor } from "./strategy-editor";
import type { FieldError, IndicatorSpec, Run, Strategy } from "./types";

const resolutions = [
  { value: "1D", label: "1 day" },
  { value: "1H", label: "1 hour" },
  { value: "15", label: "15 minutes" },
  { value: "1", label: "1 minute" },
];

const exampleStrategy: Strategy = {
  name: "MA crossover with RSI filter",
  indicators: {
    fast: { type: "sma", params: { period: 20 } },
    slow: { type: "sma", params: { period: 50 } },
    rsi: { type: "rsi", params: { period: 14 } },
  },
  entry: {
    all: [
      { left: "fast.value", op: "crosses_above", right: "slow.value" },
      { left: "rsi.value", op: "lt", right: 70 },
    ],
  },
  exit: { any: [{ left: "fast.value", op: "crosses_below", right: "slow.value" }] },
  risk: { stopLossPct: 7, takeProfitPct: 15 },
};

type Failure = { message: string; fields: FieldError[] };

export function Backtest({
  symbols,
  specs,
}: {
  symbols: string[];
  specs: IndicatorSpec[];
}) {
  const [strategy, setStrategy] = useState(exampleStrategy);
  const [run, setRun] = useState<Run>();
  const [failure, setFailure] = useState<Failure>();
  const [isRunning, setIsRunning] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setIsRunning(true);
    setFailure(undefined);
    try {
      const response = await fetch("/api/backtests", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          symbol: form.get("symbol"),
          resolution: form.get("resolution"),
          from: form.get("from"),
          to: form.get("to"),
          initialCash: Number(form.get("initialCash")),
          strategy,
        }),
      });
      const body = await response.json();
      if (response.ok) {
        setRun(body as Run);
      } else {
        setFailure({ message: body.error, fields: body.fields ?? [] });
      }
    } catch {
      setFailure({ message: "The backtester is not reachable", fields: [] });
    } finally {
      setIsRunning(false);
    }
  }

  return (
    <>
      <form onSubmit={submit} className="space-y-6">
        <fieldset className="flex flex-wrap gap-4 text-sm">
          <label className="grid gap-1">
            Symbol
            <select name="symbol" className="field">
              {symbols.map((symbol) => (
                <option key={symbol}>{symbol}</option>
              ))}
            </select>
          </label>
          <label className="grid gap-1">
            Resolution
            <select name="resolution" className="field">
              {resolutions.map(({ value, label }) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label className="grid gap-1">
            From
            <input
              name="from"
              type="date"
              required
              defaultValue="2023-01-01"
              className="field"
            />
          </label>
          <label className="grid gap-1">
            To
            <input
              name="to"
              type="date"
              required
              defaultValue="2026-12-01"
              className="field"
            />
          </label>
          <label className="grid gap-1">
            Initial cash (VND)
            <input
              name="initialCash"
              type="number"
              required
              min={1}
              defaultValue={100_000_000}
              className="field"
            />
          </label>
        </fieldset>

        <StrategyEditor
          strategy={strategy}
          onChange={setStrategy}
          specs={specs}
        />

        {failure && (
          <div role="alert" className="text-sm text-red-700">
            <p className="font-medium">⚠ {failure.message}</p>
            <ul className="list-inside list-disc">
              {failure.fields.map(({ path, message }) => (
                <li key={path + message}>
                  <code>{path}</code>: {message}
                </li>
              ))}
            </ul>
          </div>
        )}
        <button className="button-primary" disabled={isRunning}>
          {isRunning ? "Running…" : "Run backtest"}
        </button>
      </form>
      {run && <BacktestReport key={run.id} run={run} />}
    </>
  );
}
