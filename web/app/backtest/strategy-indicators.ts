import type { Comparison, Condition, Operand, Strategy } from "./types";

export const priceFields = ["close", "open", "high", "low", "volume"];

// The backtester enforces the same rule.
const indicatorNamePattern = /^[A-Za-z][A-Za-z0-9_]{0,29}$/;

function usesIndicator(operand: Operand, name: string) {
  return typeof operand === "string" && operand.startsWith(`${name}.`);
}

function comparisonUses({ left, right }: Comparison, name: string) {
  return usesIndicator(left, name) || usesIndicator(right, name);
}

function childrenOf(condition: Exclude<Condition, Comparison>) {
  return "all" in condition ? condition.all : condition.any;
}

function withChildren(
  condition: Exclude<Condition, Comparison>,
  children: Condition[],
): Condition {
  return "all" in condition ? { all: children } : { any: children };
}

function countUses(condition: Condition | undefined, name: string): number {
  if (!condition) {
    return 0;
  }
  if ("op" in condition) {
    return comparisonUses(condition, name) ? 1 : 0;
  }
  return childrenOf(condition).reduce(
    (total, child) => total + countUses(child, name),
    0,
  );
}

function removeUses(
  condition: Condition | undefined,
  name: string,
): Condition | undefined {
  if (!condition) {
    return undefined;
  }
  if ("op" in condition) {
    return comparisonUses(condition, name) ? undefined : condition;
  }
  const remaining = childrenOf(condition)
    .map((child) => removeUses(child, name))
    .filter((child) => child !== undefined);
  return remaining.length > 0 ? withChildren(condition, remaining) : undefined;
}

function renameUses(
  condition: Condition,
  from: string,
  to: string,
): Condition {
  if ("op" in condition) {
    const rename = (operand: Operand) =>
      usesIndicator(operand, from)
        ? `${to}${String(operand).slice(from.length)}`
        : operand;
    return {
      ...condition,
      left: rename(condition.left),
      right: rename(condition.right),
    };
  }
  return withChildren(
    condition,
    childrenOf(condition).map((child) => renameUses(child, from, to)),
  );
}

export function countConditionsUsing(strategy: Strategy, name: string) {
  return countUses(strategy.entry, name) + countUses(strategy.exit, name);
}

/** Removes the indicator and every condition that uses it. */
export function removeIndicator(strategy: Strategy, name: string): Strategy {
  const indicators = { ...strategy.indicators };
  delete indicators[name];
  return {
    ...strategy,
    indicators,
    entry: removeUses(strategy.entry, name) ?? { all: [] },
    exit: removeUses(strategy.exit, name),
  };
}

/** Renames the indicator, also in the conditions, and keeps its position. */
export function renameIndicator(
  strategy: Strategy,
  from: string,
  to: string,
): Strategy {
  return {
    ...strategy,
    indicators: Object.fromEntries(
      Object.entries(strategy.indicators).map(([name, indicator]) => [
        name === from ? to : name,
        indicator,
      ]),
    ),
    entry: renameUses(strategy.entry, from, to),
    exit: strategy.exit && renameUses(strategy.exit, from, to),
  };
}

/** Returns why name cannot be used, or an empty string when it can. */
export function indicatorNameError(name: string, otherNames: string[]) {
  if (!indicatorNamePattern.test(name)) {
    return "Use a letter followed by up to 29 letters, digits or _";
  }
  if (priceFields.includes(name)) {
    return `${name} is a price field`;
  }
  if (otherNames.includes(name)) {
    return `${name} is already used by another indicator`;
  }
  return "";
}
