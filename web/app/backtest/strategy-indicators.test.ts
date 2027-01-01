import assert from "node:assert/strict";
import { test } from "node:test";
import {
  countConditionsUsing,
  indicatorNameError,
  removeIndicator,
  renameIndicator,
} from "./strategy-indicators.ts";
import type { Strategy } from "./types.ts";

const strategy: Strategy = {
  name: "test",
  indicators: {
    fast: { type: "sma" },
    fast2: { type: "sma" },
    rsi: { type: "rsi" },
  },
  entry: {
    all: [
      { left: "fast.value", op: "crosses_above", right: "fast2.value" },
      { any: [{ left: 70, op: "gt", right: "rsi.value" }] },
    ],
  },
  exit: { any: [{ left: "close", op: "lt", right: "fast.value" }] },
  risk: {},
};

test("removing an indicator removes only the conditions that use it", () => {
  assert.equal(countConditionsUsing(strategy, "fast"), 2);
  const changed = removeIndicator(strategy, "fast");
  assert.deepEqual(Object.keys(changed.indicators), ["fast2", "rsi"]);
  assert.deepEqual(changed.entry, {
    all: [{ any: [{ left: 70, op: "gt", right: "rsi.value" }] }],
  });
  assert.equal(changed.exit, undefined);
});

test("removing the last used indicator leaves an empty entry", () => {
  const changed = removeIndicator(removeIndicator(strategy, "fast"), "rsi");
  assert.deepEqual(changed.entry, { all: [] });
});

test("renaming updates conditions and keeps the order", () => {
  const changed = renameIndicator(strategy, "fast", "quick");
  assert.deepEqual(Object.keys(changed.indicators), ["quick", "fast2", "rsi"]);
  assert.deepEqual(changed.entry, {
    all: [
      { left: "quick.value", op: "crosses_above", right: "fast2.value" },
      { any: [{ left: 70, op: "gt", right: "rsi.value" }] },
    ],
  });
  assert.deepEqual(changed.exit, {
    any: [{ left: "close", op: "lt", right: "quick.value" }],
  });
});

test("rejects names that are malformed, reserved or taken", () => {
  assert.equal(indicatorNameError("ma_20", ["rsi"]), "");
  for (const name of ["", "2fast", "a.b", "close", "rsi"]) {
    assert.notEqual(indicatorNameError(name, ["rsi"]), "", name);
  }
});
