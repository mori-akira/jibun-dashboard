import { describe, expect, it } from "vitest";
import {
  getDefaultBaseDate,
  HoldingsCsvError,
  parseHoldingsCsv,
} from "./financialAssetCsv";

// 銘柄と数値は架空のもの
const SBI = `"ポートフォリオ一覧",
"一括表示",
"PTS株価非表示",
"総件数：2件",
"選択範囲：1-2件",
"ページ：1",
"株式（現物/特定預り）",
"銘柄（コード）","買付日","数量","取得単価","現在値","前日比","前日比（％）","損益","損益（％）","評価額",
"1111 サンプル食品","----/--/--",100,1000,1200.5,+3,+0.17,+20050,+20.05,120050,
"222A サンプル上場投信","2025/01/17",10,2000,1900,-3,-0.30,-1000,-5.00,19000,
"株式(現物/特定預り)合計",
"評価額","含み損益","含み損益（％）","前日比","前日比（％）",
139050,+19050,+15.87,+270,+0.19,
`;

const NOMURA = `預り資産（預り証券）

商品分類,残高,うち未精算金,評価額,評価レート
"MRF/お預り金","1000","","1000",""
,,,（合計）1000

明細数From,明細数To
"1","3"

商品,銘柄コード,ティッカー,銘柄名,預り区分,保有数量,取得コスト（円）,参考時価,基準日,現在値,評価額（円）,通貨
"株式","3333","","サンプル\u3000ＥＴＦ","NISA（成長投資枠）","5","3000","","","3100","15500",""
"投信","","","サンプル\u3000ファンド","特定","12345","10000","20000","2025/01/16","","24690",""
"投信","","","サンプル\u3000ファンド","NISA（つみたて投資枠）","1","10000","20000","2025/01/16","","2",""
`;

const error = (text: string) => {
  try {
    parseHoldingsCsv(text);
  } catch (err) {
    expect(err).toBeInstanceOf(HoldingsCsvError);
    return (err as Error).message;
  }
  throw new Error("no error");
};

describe("parseHoldingsCsv", () => {
  it("SBI証券の CSV を読む", () => {
    expect(parseHoldingsCsv(SBI)).toEqual({
      account: "sbi",
      holdings: [
        {
          code: "1111",
          name: "サンプル食品",
          assetType: "stock",
          depositType: "specific",
          quantity: 100,
          unitCost: 1000,
          price: 1200.5,
        },
        {
          code: "222A",
          name: "サンプル上場投信",
          assetType: "etf",
          depositType: "specific",
          quantity: 10,
          unitCost: 2000,
          price: 1900,
        },
      ],
    });
  });

  it("野村證券の CSV を読み、預り金は除く", () => {
    const { account, holdings } = parseHoldingsCsv(NOMURA);
    expect(account).toBe("nomura");
    expect(holdings).toEqual([
      {
        code: "3333",
        name: "サンプル ETF",
        assetType: "etf",
        depositType: "nisa_growth",
        quantity: 5,
        unitCost: 3000,
        price: 3100,
      },
      {
        name: "サンプル ファンド",
        assetType: "fund",
        depositType: "specific",
        quantity: 12345,
        unitCost: 10000,
        price: 20000,
        priceDate: "2025-01-16",
      },
      expect.objectContaining({ depositType: "nisa_tsumitate", quantity: 1 }),
    ]);
  });

  it("保有一覧でないファイルを拒否する", () => {
    expect(error("a,b\n1,2")).toContain("not a holdings CSV");
    expect(error("")).toContain("not a holdings CSV");
  });

  it("一部のページだけの CSV を拒否する", () => {
    expect(
      error(
        SBI.replace("総件数：2件", "総件数：60件"),
      ),
    ).toContain("only 2 of 60");
    expect(error(NOMURA.replace('"1","3"', '"51","53"'))).toContain("51-53");
    expect(error(NOMURA.replace('"1","3"', '"1","4"'))).toContain("1-4");
  });

  it("合計や評価額が合わない CSV を拒否する", () => {
    expect(error(SBI.replace("139050,", "999999,"))).toContain("total");
    expect(error(NOMURA.replace('"24690"', '"246900000"'))).toContain(
      "valuation",
    );
  });

  it("対応していない商品・預り区分・通貨・見出しを拒否する", () => {
    expect(error(NOMURA.replace('"株式"', '"債券"'))).toContain("債券");
    expect(error(NOMURA.replace('"特定"', '"一般"'))).toContain("一般");
    expect(error(NOMURA.replace('"15500",""', '"15500","USD"'))).toContain(
      "USD",
    );
    expect(
      error(SBI.replace("株式（現物/特定預り）", "株式（現物/一般預り）")),
    ).toContain("一般預り");
  });

  it("数値でない値・列の不足・重複を拒否する", () => {
    expect(error(SBI.replace("1200.5", "--"))).toContain("--");
    expect(error(NOMURA.replace("保有数量", "数量"))).toContain("保有数量");
    expect(error(NOMURA.replace("NISA（つみたて投資枠）", "特定"))).toContain(
      "duplicated",
    );
  });
});

describe("getDefaultBaseDate", () => {
  const { holdings } = parseHoldingsCsv(NOMURA);

  it("平日はその日、土日は直前の金曜日にする", () => {
    expect(getDefaultBaseDate(new Date(2025, 0, 17, 20), holdings)).toBe(
      "2025-01-17",
    );
    expect(getDefaultBaseDate(new Date(2025, 0, 19, 20), holdings)).toBe(
      "2025-01-17",
    );
  });

  it("価格の日付より前にはしない", () => {
    expect(getDefaultBaseDate(new Date(2025, 0, 10), holdings)).toBe(
      "2025-01-16",
    );
  });
});
