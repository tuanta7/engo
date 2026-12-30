"use client";

import { useState } from "react";
import { ConditionGroupEditor, toGroup } from "./condition-group-editor";
import type { IndicatorSpec, Strategy } from "./types";

const priceFields = ["close", "open", "high", "low", "volume"];

type EditorProps = {
  strategy: Strategy;
  onChange: (strategy: Strategy) => void;
  specs: IndicatorSpec[];
};

export function StrategyEditor(props: EditorProps) {
  const [draft, setDraft] = useState<string>();
  const [draftError, setDraftError] = useState<string>();
  const { strategy, onChange } = props;
  const isJSON = draft !== undefined;

  function editDraft(text: string) {
    setDraft(text);
    try {
      onChange(JSON.parse(text) as Strategy);
      setDraftError(undefined);
    } catch (error) {
      setDraftError(String(error));
    }
  }

  const canUseForm =
    !draftError && toGroup(strategy.entry) && toGroup(strategy.exit);
  return (
    <section className="space-y-4 rounded border border-neutral-200 p-4">
      <header className="flex items-center justify-between">
        <h2 className="font-semibold">Strategy</h2>
        <button
          type="button"
          className="button"
          disabled={isJSON && !canUseForm}
          onClick={() =>
            setDraft(isJSON ? undefined : JSON.stringify(strategy, null, 2))
          }
        >
          {isJSON ? "Edit as form" : "Edit as JSON"}
        </button>
      </header>
      {isJSON ? (
        <>
          <textarea
            aria-label="Strategy JSON"
            className="field h-96 w-full font-mono"
            spellCheck={false}
            value={draft}
            onChange={(event) => editDraft(event.target.value)}
          />
          <p className="text-sm text-neutral-600">
            {draftError ??
              (canUseForm
                ? "Conditions can also be nested here."
                : "Nested conditions can only be edited as JSON.")}
          </p>
        </>
      ) : (
        <StrategyForm {...props} />
      )}
    </section>
  );
}

function StrategyForm({ strategy, onChange, specs }: EditorProps) {
  const specOf = (type: string) => specs.find((spec) => spec.type === type);
  const operands = [
    ...priceFields,
    ...Object.entries(strategy.indicators).flatMap(([name, { type }]) => {
      const outputs = specOf(type)?.outputs ?? [];
      return outputs.length > 1
        ? outputs.map((output) => `${name}.${output}`)
        : [name];
    }),
  ];

  function setIndicator(name: string, type: string, params = {}) {
    onChange({
      ...strategy,
      indicators: { ...strategy.indicators, [name]: { type, params } },
    });
  }

  function addIndicator(type: string) {
    let name = type;
    for (let n = 2; name in strategy.indicators; n++) {
      name = `${type}${n}`;
    }
    setIndicator(name, type);
  }

  function removeIndicator(name: string) {
    const indicators = { ...strategy.indicators };
    delete indicators[name];
    onChange({ ...strategy, indicators });
  }

  function setRisk(limit: keyof Strategy["risk"], value: string) {
    onChange({
      ...strategy,
      risk: { ...strategy.risk, [limit]: value ? Number(value) : undefined },
    });
  }

  return (
    <>
      <label className="grid gap-1 text-sm">
        Name
        <input
          className="field max-w-md"
          value={strategy.name}
          onChange={(event) =>
            onChange({ ...strategy, name: event.target.value })
          }
        />
      </label>

      <fieldset className="space-y-2 text-sm">
        <legend className="mb-1 font-medium">Indicators</legend>
        {Object.entries(strategy.indicators).map(([name, indicator]) => {
          const spec = specOf(indicator.type);
          return (
            <div key={name} className="flex flex-wrap items-center gap-3">
              <code className="w-20">{name}</code>
              <span className="w-36" title={spec?.description}>
                {spec?.label ?? indicator.type}
              </span>
              {spec?.params.map((param) => (
                <label key={param.name} className="flex items-center gap-1">
                  {param.name}
                  <input
                    type="number"
                    className="field w-20"
                    min={param.min}
                    max={param.max}
                    step={param.integer ? 1 : "any"}
                    required
                    value={indicator.params?.[param.name] ?? param.default}
                    onChange={(event) =>
                      setIndicator(name, indicator.type, {
                        ...indicator.params,
                        [param.name]: Number(event.target.value),
                      })
                    }
                  />
                </label>
              ))}
              <button
                type="button"
                className="button"
                aria-label={`Remove ${name}`}
                onClick={() => removeIndicator(name)}
              >
                ✕
              </button>
            </div>
          );
        })}
        <select
          aria-label="Add indicator"
          className="field"
          value=""
          onChange={(event) => addIndicator(event.target.value)}
        >
          <option value="" disabled>
            + Add indicator
          </option>
          {specs.map((spec) => (
            <option key={spec.type} value={spec.type}>
              {spec.label}
            </option>
          ))}
        </select>
      </fieldset>

      <ConditionGroupEditor
        title="Buy when"
        condition={strategy.entry}
        operands={operands}
        onChange={(entry) =>
          onChange({ ...strategy, entry: entry ?? { all: [] } })
        }
      />
      <ConditionGroupEditor
        title="Sell when"
        condition={strategy.exit}
        operands={operands}
        onChange={(exit) => onChange({ ...strategy, exit })}
      />

      <fieldset className="flex flex-wrap gap-4 text-sm">
        <legend className="mb-1 font-medium">Risk limits</legend>
        <label className="flex items-center gap-1">
          Stop loss %
          <input
            type="number"
            className="field w-20"
            min={0}
            max={99}
            step="any"
            value={strategy.risk.stopLossPct ?? ""}
            onChange={(event) => setRisk("stopLossPct", event.target.value)}
          />
        </label>
        <label className="flex items-center gap-1">
          Take profit %
          <input
            type="number"
            className="field w-20"
            min={0}
            max={1000}
            step="any"
            value={strategy.risk.takeProfitPct ?? ""}
            onChange={(event) => setRisk("takeProfitPct", event.target.value)}
          />
        </label>
      </fieldset>
    </>
  );
}
