"use client";

import type { Comparison, Condition, Operand } from "./types";

const operators = [
  { value: "crosses_above", label: "crosses above" },
  { value: "crosses_below", label: "crosses below" },
  { value: "gt", label: ">" },
  { value: "gte", label: "≥" },
  { value: "lt", label: "<" },
  { value: "lte", label: "≤" },
];

const numberOption = "a number";

type Group = { match: "all" | "any"; comparisons: Comparison[] };

/** Returns condition as one flat group, or undefined when it is nested. */
export function toGroup(condition?: Condition): Group | undefined {
  if (!condition) {
    return { match: "any", comparisons: [] };
  }
  if ("op" in condition) {
    return { match: "all", comparisons: [condition] };
  }
  const match = "all" in condition ? "all" : "any";
  const children = "all" in condition ? condition.all : condition.any;
  const comparisons = children?.filter((child) => "op" in child);
  return comparisons?.length === children?.length
    ? { match, comparisons: comparisons ?? [] }
    : undefined;
}

function toCondition({ match, comparisons }: Group): Condition | undefined {
  if (comparisons.length === 0) {
    return undefined;
  }
  return match === "all" ? { all: comparisons } : { any: comparisons };
}

export function ConditionGroupEditor({
  title,
  condition,
  operands,
  onChange,
}: {
  title: string;
  condition?: Condition;
  operands: string[];
  onChange: (condition?: Condition) => void;
}) {
  const group = toGroup(condition) ?? { match: "all", comparisons: [] };
  const { comparisons } = group;

  const change = (changed: Partial<Group>) =>
    onChange(toCondition({ ...group, ...changed }));
  const setComparison = (index: number, changed: Partial<Comparison>) =>
    change({
      comparisons: comparisons.map((comparison, i) =>
        i === index ? { ...comparison, ...changed } : comparison,
      ),
    });

  return (
    <fieldset className="space-y-2 text-sm">
      <legend className="mb-1 font-medium">{title}</legend>
      {comparisons.length > 1 && (
        <select
          aria-label={`${title}: how conditions combine`}
          className="field"
          value={group.match}
          onChange={(event) =>
            change({ match: event.target.value as Group["match"] })
          }
        >
          <option value="all">all of these are true</option>
          <option value="any">any of these is true</option>
        </select>
      )}
      {comparisons.map((comparison, index) => (
        <div key={index} className="flex flex-wrap items-center gap-2">
          <OperandInput
            label="Left side"
            value={comparison.left}
            operands={operands}
            onChange={(left) => setComparison(index, { left })}
          />
          <select
            aria-label="Operator"
            className="field"
            value={comparison.op}
            onChange={(event) => setComparison(index, { op: event.target.value })}
          >
            {operators.map(({ value, label }) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
          <OperandInput
            label="Right side"
            value={comparison.right}
            operands={operands}
            onChange={(right) => setComparison(index, { right })}
          />
          <button
            type="button"
            className="button"
            aria-label="Remove condition"
            onClick={() =>
              change({ comparisons: comparisons.filter((_, i) => i !== index) })
            }
          >
            ✕
          </button>
        </div>
      ))}
      <button
        type="button"
        className="button"
        onClick={() =>
          change({
            comparisons: [...comparisons, { left: "close", op: "gt", right: 0 }],
          })
        }
      >
        + Add condition
      </button>
    </fieldset>
  );
}

function OperandInput({
  label,
  value,
  operands,
  onChange,
}: {
  label: string;
  value: Operand;
  operands: string[];
  onChange: (value: Operand) => void;
}) {
  const isNumber = typeof value === "number";
  const isRemoved = !isNumber && !operands.includes(value);
  return (
    <>
      <select
        aria-label={label}
        className="field"
        value={isNumber ? numberOption : value}
        onChange={(event) =>
          onChange(event.target.value === numberOption ? 0 : event.target.value)
        }
      >
        {isRemoved && <option value={value}>{value} (removed)</option>}
        {operands.map((operand) => (
          <option key={operand}>{operand}</option>
        ))}
        <option>{numberOption}</option>
      </select>
      {isNumber && (
        <input
          aria-label={`${label} number`}
          type="number"
          step="any"
          required
          className="field w-24"
          value={value}
          onChange={(event) => onChange(Number(event.target.value))}
        />
      )}
    </>
  );
}
