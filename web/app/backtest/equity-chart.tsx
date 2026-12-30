"use client";

import {
  createChart,
  createSeriesMarkers,
  LineSeries,
  type SeriesMarker,
  type Time,
} from "lightweight-charts";
import { useEffect, useRef, useState } from "react";
import { formatDay, toChartTime } from "../market-time";
import type { DailyEquity, Position } from "./types";

const strategyColor = "#257de0";
const buyAndHoldColor = "#f47230";
const markerColor = "#404040";

const millions = (vnd: number) => `${(vnd / 1e6).toFixed(1)}M`;

export function EquityChart({
  equity,
  positions,
}: {
  equity: DailyEquity[];
  positions: Position[];
}) {
  const container = useRef<HTMLDivElement>(null);
  const [hoveredIndex, setHoveredIndex] = useState<number>();
  const shown = equity[hoveredIndex ?? -1] ?? equity.at(-1);

  useEffect(() => {
    const chart = createChart(container.current!, {
      autoSize: true,
      localization: { priceFormatter: millions },
      grid: { vertLines: { visible: false } },
    });
    const buyAndHold = chart.addSeries(LineSeries, {
      color: buyAndHoldColor,
      lineWidth: 2,
      priceLineVisible: false,
    });
    const strategy = chart.addSeries(LineSeries, {
      color: strategyColor,
      lineWidth: 2,
      priceLineVisible: false,
    });
    buyAndHold.setData(
      equity.map((e) => ({ time: toChartTime(e.day), value: e.buyAndHold })),
    );
    strategy.setData(
      equity.map((e) => ({ time: toChartTime(e.day), value: e.equity })),
    );
    createSeriesMarkers(strategy, tradeMarkers(equity, positions));
    chart.subscribeCrosshairMove(({ logical }) =>
      setHoveredIndex(logical ?? undefined),
    );
    chart.timeScale().fitContent();
    return () => chart.remove();
  }, [equity, positions]);

  return (
    <figure>
      <figcaption className="mb-2 flex flex-wrap gap-x-6 text-sm tabular-nums">
        <span className="font-medium">Equity, million VND</span>
        {shown && (
          <>
            <span>{formatDay(shown.day)}</span>
            <LegendEntry color={strategyColor}>
              Strategy {millions(shown.equity)}
            </LegendEntry>
            <LegendEntry color={buyAndHoldColor}>
              Buy and hold {millions(shown.buyAndHold)}
            </LegendEntry>
          </>
        )}
        <span className="text-neutral-600">▲ buy ▼ sell</span>
      </figcaption>
      <div ref={container} className="h-80" />
    </figure>
  );
}

function LegendEntry({
  color,
  children,
}: {
  color: string;
  children: React.ReactNode;
}) {
  return (
    <span className="flex items-center gap-2">
      <span className="h-0.5 w-4" style={{ backgroundColor: color }} />
      {children}
    </span>
  );
}

function tradeMarkers(
  equity: DailyEquity[],
  positions: Position[],
): SeriesMarker<Time>[] {
  const days = equity.map((e) => toChartTime(e.day));
  const dayOf = (isoTime: string) =>
    days.findLast((day) => day <= toChartTime(isoTime))!;

  return positions
    .flatMap((position): SeriesMarker<Time>[] => {
      const buy: SeriesMarker<Time> = {
        time: dayOf(position.entryTime),
        position: "belowBar",
        shape: "arrowUp",
        color: markerColor,
      };
      const sell: SeriesMarker<Time> = {
        time: dayOf(position.exitTime),
        position: "aboveBar",
        shape: "arrowDown",
        color: markerColor,
      };
      return position.exitReason === "still_open" ? [buy] : [buy, sell];
    })
    .sort((a, b) => Number(a.time) - Number(b.time));
}
