import type {
  FinancialAssetAccount,
  FinancialAssetDepositType,
  FinancialAssetHolding,
  FinancialAssetSnapshot,
  FinancialAssetTransition,
  FinancialAssetType,
} from "~/generated/api/client";

export const accountLabels: Record<FinancialAssetAccount, string> = {
  sbi: "SBI",
  nomura: "Nomura",
};

export const assetTypeLabels: Record<FinancialAssetType, string> = {
  stock: "Stock",
  etf: "ETF",
  fund: "Fund",
};

export const depositTypeLabels: Record<FinancialAssetDepositType, string> = {
  specific: "Specific",
  nisa_growth: "NISA (Growth)",
  nisa_tsumitate: "NISA (Tsumitate)",
};

export const formatYen = (value: number) => `￥${value.toLocaleString()}`;

const sign = (value: number) => (value > 0 ? "+" : value < 0 ? "-" : "");
export const formatSignedYen = (value: number) =>
  `${sign(value)}${formatYen(Math.abs(value))}`;
export const formatSignedNumber = (value: number) =>
  `${sign(value)}${Math.abs(value).toLocaleString()}`;

/** 割合を % にする。分母が0などで計算できない場合は「-」。 */
export const formatRate = (value: number | undefined, signed = false) =>
  value === undefined
    ? "-"
    : `${signed ? sign(value) : ""}${Math.abs(value * 100).toFixed(1)}%`;

export const getProfitClass = (value: number) =>
  value > 0 ? "text-green-700" : value < 0 ? "text-red-700" : "";

/**
 * 数量 × 単価を円にする。投資信託の単価は1万口あたり。端数は証券会社と同じく切り捨てる。
 * api の portfolio.go の amount と同じ計算（小さな加算は、浮動小数の誤差で1円減るのを防ぐ）。
 */
export function calcAmount(
  quantity: number,
  unitPrice: number,
  assetType: FinancialAssetType,
): number {
  const priceUnit = assetType === "fund" ? 10000 : 1;
  return Math.floor((quantity * unitPrice) / priceUnit + 1e-6);
}

export type HoldingCondition = {
  accounts: string[];
  assetTypes: string[];
  depositTypes: string[];
};

/** 条件に合う保有を返す。選択のない項目では絞り込まない。 */
export function filterHoldings(
  holdings: FinancialAssetHolding[],
  { accounts, assetTypes, depositTypes }: HoldingCondition,
): FinancialAssetHolding[] {
  const matches = (selected: string[], value: string) =>
    selected.length === 0 || selected.includes(value);
  return holdings.filter(
    (h) =>
      matches(accounts, h.account) &&
      matches(assetTypes, h.assetType) &&
      matches(depositTypes, h.depositType),
  );
}

export type HoldingTotals = {
  cost: number;
  valuation: number;
  profitLoss: number;
  /** 損益 ÷ 取得額。取得額が0なら undefined */
  profitRate?: number;
};

export function sumHoldings(holdings: FinancialAssetHolding[]): HoldingTotals {
  let cost = 0;
  let valuation = 0;
  for (const h of holdings) {
    cost += h.costAmount;
    valuation += h.valuationAmount;
  }
  const profitLoss = valuation - cost;
  return {
    cost,
    valuation,
    profitLoss,
    profitRate: cost ? profitLoss / cost : undefined,
  };
}

export type SecurityHolding = HoldingTotals & {
  securityId: string;
  code: string;
  name: string;
  assetType: FinancialAssetType;
  quantity: number;
  /** 数量で加重平均した取得単価（四捨五入） */
  unitCost: number;
  price: number;
  /** 評価額の構成比。合計が0なら undefined */
  share?: number;
  details: FinancialAssetHolding[];
};

/** 口座・預り区分ごとの保有を、銘柄ごとに合算する。 */
export function groupBySecurity(
  holdings: FinancialAssetHolding[],
): SecurityHolding[] {
  const groups = new Map<string, FinancialAssetHolding[]>();
  for (const h of holdings) {
    groups.set(h.securityId, [...(groups.get(h.securityId) ?? []), h]);
  }
  const total = sumHoldings(holdings).valuation;
  return [...groups.values()].map((details) => {
    const first = details[0]!;
    const totals = sumHoldings(details);
    const quantity = details.reduce((sum, h) => sum + h.quantity, 0);
    const cost = details.reduce((sum, h) => sum + h.quantity * h.unitCost, 0);
    return {
      ...totals,
      securityId: first.securityId,
      code: first.code ?? "",
      name: first.name,
      assetType: first.assetType,
      quantity,
      unitCost:
        details.length === 1 ? first.unitCost : Math.round(cost / quantity),
      price: first.price,
      share: total ? totals.valuation / total : undefined,
      details,
    };
  });
}

export type SecuritySortKey = "code" | "name" | "valuation" | "profitLoss";

export function sortSecurities(
  securities: SecurityHolding[],
  key: SecuritySortKey,
  direction: "asc" | "desc",
): SecurityHolding[] {
  const order = direction === "asc" ? 1 : -1;
  return [...securities].sort((a, b) => {
    const [x, y] = [a[key], b[key]];
    // コードのない銘柄は、並び順によらず最後にする
    if (x === "" || y === "") {
      return x === y ? 0 : x === "" ? 1 : -1;
    }
    return typeof x === "number" && typeof y === "number"
      ? (x - y) * order
      : String(x).localeCompare(String(y), "ja") * order;
  });
}

export type CompositionKey = "assetType" | "account" | "depositType";

const compositionLabels: Record<CompositionKey, Record<string, string>> = {
  assetType: assetTypeLabels,
  account: accountLabels,
  depositType: depositTypeLabels,
};
// 区分ごとに固定で割り当てる（金額の順位や、保有の有無で色を変えない）
const COMPOSITION_COLORS = ["#2a78d6", "#eb6834", "#1baf7a"];

export type CompositionItem = {
  key: string;
  label: string;
  color: string;
  valuation: number;
  /** 評価額の構成比。合計が0なら undefined */
  share?: number;
};

/** 評価額の内訳を、指定した区分で集計する。保有のない区分は含めない。 */
export function getComposition(
  { breakdowns }: FinancialAssetTransition,
  key: CompositionKey,
): CompositionItem[] {
  const total = breakdowns.reduce((sum, b) => sum + b.valuationAmount, 0);
  return Object.entries(compositionLabels[key]).flatMap(([value, label], i) => {
    const items = breakdowns.filter((b) => b[key] === value);
    if (items.length === 0) {
      return [];
    }
    const valuation = items.reduce((sum, b) => sum + b.valuationAmount, 0);
    return {
      key: value,
      label,
      color: COMPOSITION_COLORS[i] ?? "#888",
      valuation,
      share: total ? valuation / total : undefined,
    };
  });
}

/** 口座ごとに、最後に取り込んだ日時を返す（基準日の新しさは問わない）。 */
export function getLastImportedAt(
  snapshots: FinancialAssetSnapshot[],
): Map<FinancialAssetAccount, string> {
  const dates = new Map<FinancialAssetAccount, string>();
  for (const { account, updatedAt } of snapshots) {
    if (updatedAt > (dates.get(account) ?? "")) {
      dates.set(account, updatedAt);
    }
  }
  return dates;
}

/** 口座ごとの、最新の取込の基準日。 */
export function getLatestBaseDates(
  snapshots: FinancialAssetSnapshot[],
): Map<FinancialAssetAccount, string> {
  const dates = new Map<FinancialAssetAccount, string>();
  for (const { account, baseDate } of snapshots) {
    if (baseDate > (dates.get(account) ?? "")) {
      dates.set(account, baseDate);
    }
  }
  return dates;
}

/** その月に取込がなく、前の月までの保有数量を引き継いでいる口座。 */
export function getCarriedAccounts(
  targetMonth: string,
  snapshots: FinancialAssetSnapshot[],
): FinancialAssetAccount[] {
  const months = snapshots.map(({ account, baseDate }) => ({
    account,
    month: baseDate.slice(0, 7),
  }));
  return (Object.keys(accountLabels) as FinancialAssetAccount[]).filter(
    (account) =>
      months.some((m) => m.account === account && m.month < targetMonth) &&
      !months.some((m) => m.account === account && m.month === targetMonth),
  );
}

/** 最新の月の評価額の、前月末からの増減。前月がなければ undefined。 */
export function getMonthlyChange(
  transitions: FinancialAssetTransition[],
): { amount: number; rate?: number } | undefined {
  const [previous, current] = transitions.slice(-2);
  if (!previous || !current) {
    return undefined;
  }
  const amount = current.valuationAmount - previous.valuationAmount;
  return {
    amount,
    rate: previous.valuationAmount
      ? amount / previous.valuationAmount
      : undefined,
  };
}
