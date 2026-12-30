import assert from "node:assert/strict";
import { test } from "node:test";
import { OHLCSeries, type OHLCUpdate } from "./ohlc-series.ts";

function ohlc(minute: number, v: number) {
  const openTime = new Date(Date.UTC(2026, 11, 16, 2, minute)).toISOString();
  return { openTime, o: 1, h: 1, l: 1, c: 1, v };
}

function update(minute: number, v: number, state: OHLCUpdate["state"]) {
  return { ...ohlc(minute, v), state };
}

function volumes(series: OHLCSeries) {
  return series.sorted().map(({ v, state }) => [v, state]);
}

test("keeps updates received while history was loading", () => {
  const series = new OHLCSeries();
  series.startLoading();
  series.apply(update(1, 20, "corrected"));
  series.apply(update(2, 5, "live"));
  series.finishLoading([ohlc(0, 10), ohlc(1, 15)]);
  assert.deepEqual(volumes(series), [
    [10, "closed"],
    [20, "corrected"],
    [5, "live"],
  ]);
});

test("reloading replaces what was missed", () => {
  const series = new OHLCSeries();
  series.apply(update(0, 10, "closed"));
  series.apply(update(1, 5, "live"));
  series.startLoading();
  series.finishLoading([ohlc(0, 12), ohlc(1, 30), ohlc(2, 40)]);
  assert.deepEqual(volumes(series), [
    [12, "closed"],
    [30, "closed"],
    [40, "closed"],
  ]);
});

test("never replaces a final period with an older state", () => {
  const series = new OHLCSeries();
  series.apply(update(0, 10, "corrected"));
  series.apply(update(0, 9, "closed"));
  series.apply(update(0, 8, "live"));
  assert.deepEqual(volumes(series), [[10, "corrected"]]);
});

test("detects a period that never closed", () => {
  const series = new OHLCSeries();
  series.apply(update(0, 10, "live"));
  assert.equal(series.isMissingClose(), false);
  series.apply(update(1, 10, "live"));
  assert.equal(series.isMissingClose(), true);
  series.apply(update(0, 10, "closed"));
  assert.equal(series.isMissingClose(), false);
});
