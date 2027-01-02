"use client";

import { useEffect, useState } from "react";
import { OHLCSeries, type OHLC, type OHLCUpdate } from "./ohlc-series";

export type ConnectionStatus = "connecting" | "live" | "reconnecting";

type ServerMessage =
  | { type: "subscribed" | "unsubscribed" | "resync" }
  | { type: "ohlc"; data: OHLCUpdate }
  | { type: "error"; message: string };

const firstRetryDelayMs = 500;
const maxRetryDelayMs = 15_000;
// The server stores a closed period before announcing it, so its close always
// arrives slightly after the next period has started.
const closeGraceMs = 10_000;

function webSocketURL() {
  const apiURL =
    process.env.NEXT_PUBLIC_API_URL ??
    `http://${window.location.hostname}:8000`;
  return `${apiURL.replace(/^http/, "ws")}/ws`;
}

/**
 * Follows the 1-minute OHLC of symbol. History is loaded only after the
 * subscription is active, so no period can fall between the two, and again
 * whenever updates may have been lost.
 */
export function useLiveOHLC(symbol: string) {
  const [ohlc, setOHLC] = useState<OHLCUpdate[]>([]);
  const [status, setStatus] = useState<ConnectionStatus>("connecting");

  useEffect(() => {
    const series = new OHLCSeries();
    const aborted = new AbortController();
    let socket: WebSocket;
    let failedAttempts = 0;
    let retryTimer: ReturnType<typeof setTimeout>;
    let closeCheckTimer: ReturnType<typeof setTimeout> | undefined;

    async function loadHistory(connection: WebSocket) {
      series.startLoading();
      try {
        const response = await fetch(
          `/api/ohlc?${new URLSearchParams({ symbol })}`,
          { signal: aborted.signal },
        );
        if (!response.ok) {
          throw new Error(`history: ${response.status}`);
        }
        series.finishLoading((await response.json()) as OHLC[]);
        failedAttempts = 0;
        setOHLC(series.sorted());
        setStatus("live");
      } catch {
        connection.close(); // retried together with the connection
      }
    }

    function checkClosesLater(connection: WebSocket) {
      closeCheckTimer ??= setTimeout(() => {
        closeCheckTimer = undefined;
        if (series.isMissingClose()) {
          void loadHistory(connection);
        }
      }, closeGraceMs);
    }

    function connect() {
      const connection = new WebSocket(webSocketURL());
      socket = connection;
      connection.onopen = () =>
        connection.send(
          JSON.stringify({ action: "subscribe", topics: [`ohlc.1.${symbol}`] }),
        );
      connection.onmessage = (event) => {
        const message = JSON.parse(event.data) as ServerMessage;
        switch (message.type) {
          case "subscribed":
          case "resync":
            void loadHistory(connection);
            break;
          case "ohlc":
            series.apply(message.data);
            setOHLC(series.sorted());
            if (series.isMissingClose()) {
              checkClosesLater(connection);
            }
            break;
        }
      };
      connection.onclose = () => {
        if (aborted.signal.aborted) {
          return;
        }
        setStatus("reconnecting");
        const delay = Math.min(
          maxRetryDelayMs,
          firstRetryDelayMs * 2 ** failedAttempts,
        );
        failedAttempts++;
        retryTimer = setTimeout(connect, delay * (0.5 + Math.random() / 2));
      };
    }

    connect();
    return () => {
      aborted.abort();
      clearTimeout(retryTimer);
      clearTimeout(closeCheckTimer);
      socket.close();
    };
  }, [symbol]);

  return { ohlc, status };
}
