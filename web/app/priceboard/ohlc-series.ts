export type OHLC = {
  openTime: string;
  o: number;
  h: number;
  l: number;
  c: number;
  v: number;
};

export type OHLCUpdate = OHLC & { state: "live" | "closed" | "corrected" };

/**
 * Merges the loaded history with live updates, which arrive in any order:
 * updates keep coming while history is loading, and a closed period can arrive
 * after the next one has started.
 */
export class OHLCSeries {
  private periods = new Map<number, OHLCUpdate>();
  private updatedWhileLoading = new Set<number>();

  startLoading() {
    this.updatedWhileLoading.clear();
  }

  finishLoading(history: OHLC[]) {
    for (const ohlc of history) {
      const time = Date.parse(ohlc.openTime);
      const current = this.periods.get(time);
      const isNewerThanHistory =
        this.updatedWhileLoading.has(time) && current?.state !== "live";
      if (!isNewerThanHistory) {
        this.periods.set(time, { ...ohlc, state: "closed" });
      }
    }
  }

  apply(update: OHLCUpdate) {
    const time = Date.parse(update.openTime);
    const current = this.periods.get(time);
    if (update.state === "live" && current && current.state !== "live") {
      return;
    }
    if (update.state === "closed" && current?.state === "corrected") {
      return;
    }
    this.periods.set(time, update);
    this.updatedWhileLoading.add(time);
  }

  /** Reports whether a period was never closed although a later one started. */
  isMissingClose() {
    const states = this.sorted().map((ohlc) => ohlc.state);
    return states.slice(0, -1).includes("live");
  }

  sorted() {
    return [...this.periods.entries()]
      .sort(([a], [b]) => a - b)
      .map(([, ohlc]) => ohlc);
  }
}
