export type IndicatorSpec = {
  type: string;
  label: string;
  description: string;
  params: {
    name: string;
    default: number;
    min: number;
    max: number;
    integer: boolean;
  }[];
  outputs: string[];
};

export type Operand = string | number;

export type Comparison = { left: Operand; op: string; right: Operand };

export type Condition =
  | Comparison
  | { all: Condition[] }
  | { any: Condition[] };

export type Strategy = {
  name: string;
  indicators: Record<
    string,
    { type: string; params?: Record<string, number> }
  >;
  entry: Condition;
  exit?: Condition;
  risk: { stopLossPct?: number; takeProfitPct?: number };
};

export type Position = {
  entryTime: string;
  entryPrice: number;
  exitTime: string;
  exitPrice: number;
  exitReason: "signal" | "stop_loss" | "take_profit" | "still_open";
  quantity: number;
  fees: number;
  tax: number;
  profit: number;
  returnPct: number;
};

export type DailyEquity = { day: string; equity: number; buyAndHold: number };

export type Run = {
  id: string;
  request: { symbol: string; resolution: string; strategy: Strategy };
  firstOpenTime: string;
  lastOpenTime: string;
  ohlcCount: number;
  result: {
    metrics: {
      finalEquity: number;
      totalReturnPct: number;
      buyAndHoldReturnPct: number;
      cagrPct: number | null;
      maxDrawdownPct: number;
      sharpeRatio: number | null;
      closedPositions: number;
      winRatePct: number | null;
      profitFactor: number | null;
      exposurePct: number;
    };
    positions: Position[] | null;
    equity: DailyEquity[];
  };
};

export type FieldError = { path: string; message: string };
