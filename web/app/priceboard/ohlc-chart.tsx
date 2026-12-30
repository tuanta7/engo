"use client";

import {
  CandlestickSeries,
  createChart,
  type IChartApi,
  type ISeriesApi,
} from "lightweight-charts";
import { useEffect, useRef, useState } from "react";
import { formatDateTime, toChartTime } from "../market-time";
import { useLiveOHLC, type ConnectionStatus } from "./use-live-ohlc";

const statusLabels: Record<ConnectionStatus, string> = {
  connecting: "○ Connecting…",
  live: "● Live",
  reconnecting: "◌ Reconnecting…",
};

export function OHLCChart({ symbol }: { symbol: string }) {
  const { ohlc, status } = useLiveOHLC(symbol);
  const container = useRef<HTMLDivElement>(null);
  const chart = useRef<IChartApi>(null);
  const series = useRef<ISeriesApi<"Candlestick">>(null);
  const isFitted = useRef(false);
  const [hoveredIndex, setHoveredIndex] = useState<number>();
  const shown = ohlc[hoveredIndex ?? -1] ?? ohlc.at(-1);

  useEffect(() => {
    const created = createChart(container.current!, {
      height: 500,
      autoSize: true,
      timeScale: { timeVisible: true, secondsVisible: false },
    });
    chart.current = created;
    series.current = created.addSeries(CandlestickSeries);
    isFitted.current = false;
    created.subscribeCrosshairMove(({ logical }) =>
      setHoveredIndex(logical ?? undefined),
    );
    return () => created.remove();
  }, []);

  useEffect(() => {
    series.current?.setData(
      ohlc.map((period) => ({
        time: toChartTime(period.openTime),
        open: period.o,
        high: period.h,
        low: period.l,
        close: period.c,
      })),
    );
    if (!isFitted.current && ohlc.length > 0) {
      chart.current?.timeScale().fitContent();
      isFitted.current = true;
    }
  }, [ohlc]);

  return (
    <>
      <p className="my-3 flex flex-wrap gap-x-4 text-sm tabular-nums">
        <span role="status">{statusLabels[status]}</span>
        {shown && (
          <span>
            {formatDateTime(shown.openTime)} · O {shown.o} H {shown.h} L{" "}
            {shown.l} C {shown.c} V {shown.v.toLocaleString("en-US")}
          </span>
        )}
      </p>
      <div ref={container} className="h-[500px]" />
    </>
  );
}
