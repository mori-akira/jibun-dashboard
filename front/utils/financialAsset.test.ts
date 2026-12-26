import { describe, expect, it } from "vitest";
import type {
  FinancialAssetHolding,
  FinancialAssetSnapshot,
  FinancialAssetTransition,
} from "~/generated/api/client";
import {
  calcAmount,
  filterHoldings,
  formatRate,
  formatSignedNumber,
  formatSignedYen,
  getCarriedAccounts,
  getComposition,
  getLastImportedAt,
  getLatestBaseDates,
  getMonthlyChange,
  groupBySecurity,
  sumHoldings,
} from "./financialAsset";

const holding = (h: Partial<FinancialAssetHolding>): FinancialAssetHolding => ({
  securityId: "stock-1",
  code: "1111",
  name: "サンプル食品",
  assetType: "stock",
  account: "sbi",
  baseDate: "2025-01-17",
  depositType: "specific",
  quantity: 100,
  unitCost: 1000,
  priceUnit: 1,
  price: 1500,
  priceDate: "2025-01-17",
  priceSource: "csv",
  costAmount: 100000,
  valuationAmount: 150000,
  profitLoss: 50000,
  ...h,
});
const fund = {
  securityId: "fund-1",
  code: undefined,
  name: "サンプルファンド",
  assetType: "fund",
  account: "nomura",
  priceUnit: 10000,
  price: 20000,
} as const;
const holdings = [
  holding({}),
  holding({
    ...fund,
    quantity: 10000,
    unitCost: 10000,
    costAmount: 10000,
    valuationAmount: 20000,
  }),
  holding({
    ...fund,
    depositType: "nisa_growth",
    quantity: 30000,
    unitCost: 30000,
    costAmount: 90000,
    valuationAmount: 60000,
  }),
];

describe("calcAmount", () => {
  it("投資信託の単価は1万口あたりとし、端数を切り捨てる", () => {
    expect(calcAmount(12345, 20001, "fund")).toBe(24691);
    expect(calcAmount(3, 1301.5, "stock")).toBe(3904);
  });

  it("浮動小数の誤差で1円減らない", () => {
    expect(calcAmount(100, 1.1, "stock")).toBe(110);
    expect(calcAmount(100, 0.29, "stock")).toBe(29);
  });
});

describe("filterHoldings", () => {
  const none = { keyword: "", accounts: [], assetTypes: [], depositTypes: [] };

  it("選択のない項目では絞り込まない", () => {
    expect(filterHoldings(holdings, none)).toHaveLength(3);
  });

  it("項目の中は OR、項目の間は AND で絞り込む", () => {
    expect(
      filterHoldings(holdings, { ...none, accounts: ["sbi", "nomura"] }),
    ).toHaveLength(3);
    expect(
      filterHoldings(holdings, {
        ...none,
        accounts: ["nomura"],
        assetTypes: ["fund"],
        depositTypes: ["nisa_growth"],
      }),
    ).toEqual([holdings[2]]);
  });

  it("コードか銘柄名の一部で絞り込み、全角・半角と大文字・小文字を区別しない", () => {
    const targets = [
      holding({ code: "546A", name: "銘柄A" }),
      holding({ code: undefined, name: "ｅＭＡＸＩＳ Slim 国内株式" }),
    ];
    const search = (keyword: string) =>
      filterHoldings(targets, { ...none, keyword }).map((h) => h.name);
    expect(search("46a")).toEqual([targets[0]!.name]);
    expect(search("５４６")).toEqual([targets[0]!.name]);
    expect(search(" emaxis slim ")).toEqual([targets[1]!.name]);
    expect(search("国内")).toEqual([targets[1]!.name]);
    expect(search("%")).toEqual([]);
    expect(search(" ")).toHaveLength(2);
  });
});

describe("groupBySecurity", () => {
  it("同じ銘柄を合算し、取得単価を加重平均にする", () => {
    const groups = groupBySecurity(holdings);
    expect(groups).toHaveLength(2);
    expect(groups[1]).toMatchObject({
      securityId: "fund-1",
      code: "",
      quantity: 40000,
      unitCost: 25000,
      cost: 100000,
      valuation: 80000,
      profitLoss: -20000,
      profitRate: -0.2,
      details: [holdings[1], holdings[2]],
    });
    expect(groups[1]!.share).toBeCloseTo(80000 / 230000);
  });

  it("保有が1件なら取得単価をそのまま使う", () => {
    expect(groupBySecurity([holding({ unitCost: 1000.5 })])[0]!.unitCost).toBe(
      1000.5,
    );
  });
});

describe("sumHoldings", () => {
  it("取得額が0なら損益率を出さない", () => {
    expect(sumHoldings([])).toEqual({
      cost: 0,
      valuation: 0,
      profitLoss: 0,
      profitRate: undefined,
    });
  });
});

describe("format", () => {
  it("符号と割合を付ける", () => {
    expect(formatSignedYen(1234)).toBe("+￥1,234");
    expect(formatSignedYen(-1234)).toBe("-￥1,234");
    expect(formatSignedYen(0)).toBe("￥0");
    expect(formatSignedNumber(1234.5)).toBe("+1,234.5");
    expect(formatSignedNumber(182.3 - 153.1)).toBe("+29.2");
    expect(formatSignedNumber(-1234)).toBe("-1,234");
    expect(formatSignedNumber(0)).toBe("0");
    expect(formatRate(-0.1234, true)).toBe("-12.3%");
    expect(formatRate(0.1234)).toBe("12.3%");
    expect(formatRate(undefined)).toBe("-");
  });
});

const snapshot = (
  account: FinancialAssetSnapshot["account"],
  baseDate: string,
): FinancialAssetSnapshot => ({
  account,
  baseDate,
  holdingCount: 1,
  createdAt: "",
  updatedAt: "",
});
const transition = (
  targetMonth: string,
  valuationAmount: number,
  breakdowns: FinancialAssetTransition["breakdowns"] = [],
): FinancialAssetTransition => ({
  targetMonth,
  costAmount: 0,
  valuationAmount,
  breakdowns,
});

describe("getComposition", () => {
  const target = transition("2025-01", 1000, [
    {
      assetType: "fund",
      account: "nomura",
      depositType: "specific",
      costAmount: 0,
      valuationAmount: 300,
    },
    {
      assetType: "fund",
      account: "nomura",
      depositType: "nisa_growth",
      costAmount: 0,
      valuationAmount: 100,
    },
    {
      assetType: "stock",
      account: "sbi",
      depositType: "specific",
      costAmount: 0,
      valuationAmount: 600,
    },
  ]);

  it("区分ごとに合算し、保有のない区分を除く", () => {
    expect(getComposition(target, "assetType")).toMatchObject([
      { key: "stock", valuation: 600, share: 0.6 },
      { key: "fund", valuation: 400, share: 0.4 },
    ]);
    expect(getComposition(target, "depositType")).toMatchObject([
      { key: "specific", valuation: 900 },
      { key: "nisa_growth", valuation: 100 },
    ]);
  });

  it("保有のない区分があっても色を変えない", () => {
    const colors = (t: FinancialAssetTransition) =>
      getComposition(t, "assetType").find((c) => c.key === "fund")?.color;
    expect(
      colors({ ...target, breakdowns: target.breakdowns.slice(0, 1) }),
    ).toBe(colors(target));
  });
});

describe("取込の履歴", () => {
  const snapshots = [
    snapshot("sbi", "2025-03-05"),
    snapshot("nomura", "2025-01-10"),
    snapshot("sbi", "2025-01-20"),
  ];

  it("口座ごとの最新の基準日を返す", () => {
    expect(Object.fromEntries(getLatestBaseDates(snapshots))).toEqual({
      sbi: "2025-03-05",
      nomura: "2025-01-10",
    });
  });

  it("口座ごとに、最後に取り込んだ日時を返す", () => {
    const result = getLastImportedAt([
      // 新しい基準日より後に、古い基準日を取り込み直した場合
      {
        ...snapshot("sbi", "2025-03-05"),
        updatedAt: "2025-03-05T10:00:00+09:00",
      },
      {
        ...snapshot("sbi", "2025-01-20"),
        updatedAt: "2025-03-06T10:00:00+09:00",
      },
      {
        ...snapshot("nomura", "2025-01-10"),
        updatedAt: "2025-01-10T10:00:00+09:00",
      },
    ]);
    expect(Object.fromEntries(result)).toEqual({
      sbi: "2025-03-06T10:00:00+09:00",
      nomura: "2025-01-10T10:00:00+09:00",
    });
  });

  it("その月に取込のない口座を返す", () => {
    expect(getCarriedAccounts("2025-01", snapshots)).toEqual([]);
    expect(getCarriedAccounts("2025-02", snapshots)).toEqual(["sbi", "nomura"]);
    expect(getCarriedAccounts("2025-03", snapshots)).toEqual(["nomura"]);
  });

  it("最初の取込より前の月は、引き継ぎとしない", () => {
    expect(getCarriedAccounts("2024-12", snapshots)).toEqual([]);
  });
});

describe("getMonthlyChange", () => {
  it("前月との差と割合を返す", () => {
    expect(
      getMonthlyChange([
        transition("2025-01", 500),
        transition("2025-02", 1000),
        transition("2025-03", 900),
      ]),
    ).toEqual({ amount: -100, rate: -0.1 });
  });

  it("前月がなければ undefined、前月が0なら割合だけ undefined を返す", () => {
    expect(getMonthlyChange([])).toBeUndefined();
    expect(getMonthlyChange([transition("2025-01", 500)])).toBeUndefined();
    expect(
      getMonthlyChange([transition("2025-01", 0), transition("2025-02", 10)]),
    ).toEqual({ amount: 10, rate: undefined });
  });
});
