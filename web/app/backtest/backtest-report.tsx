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
    <section className="mt-8 space-y-6">
      <header>
        <h2>
          {run.request.symbol} · {run.request.strategy.name}
        </h2>
        <p>
          Tested {formatDay(run.firstOpenTime)} to {formatDay(run.lastOpenTime)}{" "}
          ({vnd(run.ohlcCount)} OHLC). Final equity {vnd(metrics.finalEquity)}{" "}
          VND.
        </p>
      </header>

      <dl className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        {figures.map(([label, value]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>

      <EquityChart equity={equity} positions={positions} />

      <div className="overflow-x-auto">
        <table className="w-full text-right">
          <caption className="mb-2 text-left">
            Positions ({positions.length}), prices and amounts in VND
          </caption>
          <thead>
            <tr>
              {["Bought", "Price", "Sold", "Price", "Shares", "Fees + tax", "Profit", "Return", "Closed by"].map(
                (heading, i) => (
                  <th key={i}>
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
                >
                  <td>{formatTime(position.entryTime)}</td>
                  <td>{vnd(position.entryPrice)}</td>
                  <td>
                    {isOpen ? "–" : formatTime(position.exitTime)}
                  </td>
                  <td>{vnd(position.exitPrice)}</td>
                  <td>{vnd(position.quantity)}</td>
                  <td>
                    {vnd(position.fees + position.tax)}
                  </td>
                  <td>{vnd(position.profit)}</td>
                  <td>{percent(position.returnPct)}</td>
                  <td>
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
