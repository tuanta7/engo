import { formatDateTime, formatDay } from "../market-time";
import { EquityChart } from "./equity-chart";
import type { Position, Run } from "./types";

const exitReasonLabels: Record<Position["exitReason"], string> = {
  signal: "Signal",
  stop_loss: "Stop loss",
  take_profit: "Take profit",
  still_open: "Still open",
};

const vnd = (amount: number) => amount.toLocaleString("en-US");
const decimal = (value: number | null) => value?.toFixed(2) ?? "–";
const percent = (value: number | null) =>
  value === null ? "–" : `${value.toFixed(2)}%`;

export function BacktestReport({ run }: { run: Run }) {
  const { metrics, equity } = run.result;
  const positions = run.result.positions ?? [];
  const isDaily = run.request.resolution === "1D";
  const formatTime = isDaily ? formatDay : formatDateTime;
  const figures = [
    ["Total return", percent(metrics.totalReturnPct)],
    ["Buy and hold", percent(metrics.buyAndHoldReturnPct)],
    ["Yearly return (CAGR)", percent(metrics.cagrPct)],
    ["Max drawdown", percent(metrics.maxDrawdownPct)],
    ["Sharpe ratio", decimal(metrics.sharpeRatio)],
    ["Win rate", percent(metrics.winRatePct)],
    ["Profit factor", decimal(metrics.profitFactor)],
    ["Time in market", percent(metrics.exposurePct)],
  ];

  return (
    <section className="mt-8 space-y-6 border-t border-neutral-200 pt-6">
      <header>
        <h2 className="text-lg font-semibold">
          {run.request.symbol} · {run.request.strategy.name}
        </h2>
        <p className="text-sm text-neutral-600">
          Tested {formatDay(run.firstOpenTime)} to {formatDay(run.lastOpenTime)}{" "}
          ({vnd(run.ohlcCount)} OHLC). Final equity {vnd(metrics.finalEquity)}{" "}
          VND.
        </p>
      </header>

      <dl className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        {figures.map(([label, value]) => (
          <div key={label}>
            <dt className="text-sm text-neutral-600">{label}</dt>
            <dd className="text-xl font-semibold tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>

      <EquityChart equity={equity} positions={positions} />

      <div className="overflow-x-auto">
        <table className="w-full text-right text-sm tabular-nums">
          <caption className="mb-2 text-left font-medium">
            Positions ({positions.length}), prices and amounts in VND
          </caption>
          <thead className="border-b border-neutral-300 text-neutral-600">
            <tr>
              {["Bought", "Price", "Sold", "Price", "Shares", "Fees + tax", "Profit", "Return", "Closed by"].map(
                (heading, i) => (
                  <th key={i} className="px-2 py-1 font-medium">
                    {heading}
                  </th>
                ),
              )}
            </tr>
          </thead>
          <tbody>
            {positions.map((position) => {
              const isOpen = position.exitReason === "still_open";
              return (
                <tr
                  key={position.entryTime}
                  className="border-b border-neutral-100"
                >
                  <td className="px-2 py-1">{formatTime(position.entryTime)}</td>
                  <td className="px-2 py-1">{vnd(position.entryPrice)}</td>
                  <td className="px-2 py-1">
                    {isOpen ? "–" : formatTime(position.exitTime)}
                  </td>
                  <td className="px-2 py-1">{vnd(position.exitPrice)}</td>
                  <td className="px-2 py-1">{vnd(position.quantity)}</td>
                  <td className="px-2 py-1">
                    {vnd(position.fees + position.tax)}
                  </td>
                  <td className="px-2 py-1">{vnd(position.profit)}</td>
                  <td className="px-2 py-1">{percent(position.returnPct)}</td>
                  <td className="px-2 py-1">
                    {exitReasonLabels[position.exitReason]}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}
