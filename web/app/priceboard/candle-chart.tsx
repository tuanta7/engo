"use client";

import {
  CandlestickSeries,
  createChart,
  type UTCTimestamp,
} from "lightweight-charts";
import { useEffect, useRef, useState } from "react";
import type { Candle } from "./api";

const vietnamOffsetSeconds = 7 * 60 * 60;

export function CandleChart({ candles }: { candles: Candle[] }) {
  const container = useRef<HTMLDivElement>(null);
  const [hoveredIndex, setHoveredIndex] = useState<number>();
  const candle = candles[hoveredIndex ?? -1] ?? candles.at(-1);

  useEffect(() => {
    if (!container.current) {
      return;
    }
    const chart = createChart(container.current, {
      height: 500,
      timeScale: { timeVisible: true, secondsVisible: false },
    });
    chart.addSeries(CandlestickSeries).setData(
      candles.map((candle) => ({
        time: (Date.parse(candle.openTime) / 1000 +
          vietnamOffsetSeconds) as UTCTimestamp,
        open: candle.o,
        high: candle.h,
        low: candle.l,
        close: candle.c,
      })),
    );
    chart.subscribeCrosshairMove(({ logical }) =>
      setHoveredIndex(logical ?? undefined),
    );
    chart.timeScale().fitContent();
    return () => chart.remove();
  }, [candles]);

  return (
    <>
      {candle && (
        <p>
          {new Date(candle.openTime).toLocaleString("en-GB", {
            timeZone: "Asia/Ho_Chi_Minh",
          })}{" "}
          O {candle.o} H {candle.h} L {candle.l} C {candle.c} V{" "}
          {candle.v.toLocaleString("en-US")}
        </p>
      )}
      <div ref={container} />
    </>
  );
}
