import type {
  FinancialAssetAccount,
  FinancialAssetDepositType,
  FinancialAssetSnapshotHolding,
  FinancialAssetType,
} from "~/generated/api/client";
import { parseCsv } from "./csv";
import { formatLocalDate } from "./date";
import { calcAmount } from "./financialAsset";

export type HoldingsCsv = {
  account: FinancialAssetAccount;
  holdings: FinancialAssetSnapshotHolding[];
};

/** CSV を取り込めない理由。message はそのまま画面に表示する。 */
export class HoldingsCsvError extends Error {}

/**
 * 証券会社の保有一覧の CSV を読む。どの証券会社のものかは内容から判別する。
 * 読めない行や対応していない商品があれば、黙って除かずにエラーにする。
 */
export function parseHoldingsCsv(text: string): HoldingsCsv {
  const rows = parseCsv(text).map((row) => row.map(normalize));
  const title = rows[0]?.[0] ?? "";
  let result: HoldingsCsv;
  if (title === "ポートフォリオ一覧") {
    result = { account: "sbi", holdings: parseSbi(rows) };
  } else if (title.startsWith("預り資産")) {
    result = { account: "nomura", holdings: parseNomura(rows) };
  } else {
    throw new HoldingsCsvError(
      "This file is not a holdings CSV of SBI or Nomura.",
    );
  }
  checkDuplicates(result.holdings);
  return result;
}

/**
 * 取込の基準日の初期値。ファイルを保存した日（土日なら直前の金曜日）と、CSV にある価格の日付のうち新しい方。
 */
export function getDefaultBaseDate(
  savedAt: Date,
  holdings: FinancialAssetSnapshotHolding[],
): string {
  const date = new Date(savedAt);
  while (date.getDay() === 0 || date.getDay() === 6) {
    date.setDate(date.getDate() - 1);
  }
  return [formatLocalDate(date), getLatestPriceDate(holdings)].reduce((a, b) =>
    a > b ? a : b,
  );
}

/** 価格の日付のうち最も新しいもの。なければ空文字。 */
export function getLatestPriceDate(
  holdings: FinancialAssetSnapshotHolding[],
): string {
  return holdings.reduce(
    (latest, { priceDate = "" }) => (priceDate > latest ? priceDate : latest),
    "",
  );
}

// 全角・半角の違いをなくす。銘柄名も、表示を揃えるため半角にする
const normalize = (value: string) => value.normalize("NFKC").trim();

// SBI証券のポートフォリオ一覧。「株式(現物/特定預り)」の見出し、列名、明細、合計の順に並ぶ
function parseSbi(rows: string[][]): FinancialAssetSnapshotHolding[] {
  const holdings: FinancialAssetSnapshotHolding[] = [];
  let count: number | undefined;
  let range: number[] | undefined;
  let expectedTotal: number | undefined;
  let total = 0;
  let inSection = false;
  let column: ((row: string[], name: string) => string) | undefined;

  for (let i = 0; i < rows.length; i++) {
    const row = rows[i]!;
    const first = row[0] ?? "";
    const single = row.slice(1).every((cell) => !cell);
    if (single) {
      const countMatch = first.match(/^総件数:(\d+)件$/);
      const rangeMatch = first.match(/^選択範囲:(\d+)-(\d+)件$/);
      if (countMatch) {
        count = Number(countMatch[1]);
      } else if (rangeMatch) {
        range = [Number(rangeMatch[1]), Number(rangeMatch[2])];
      } else if (first === "株式(現物/特定預り)") {
        inSection = true;
      } else if (first === "株式(現物/特定預り)合計") {
        expectedTotal = toNumber(rows[i + 2]?.[0], first);
        inSection = false;
        i += 2;
      } else if (/預り|投資信託/.test(first)) {
        throw new HoldingsCsvError(`This section is not supported: ${first}`);
      }
      continue;
    }
    if (!inSection) {
      throw new HoldingsCsvError(`Unexpected row: ${first}`);
    }
    if (first === "銘柄(コード)") {
      column = columnReader(row);
      continue;
    }
    const security = first.match(/^([0-9A-Z]{4,5})\s+(.+)$/);
    if (!security || !column) {
      throw new HoldingsCsvError(`Unexpected row: ${first}`);
    }
    const [, code, name] = security as unknown as [string, string, string];
    const valuation = toNumber(column(row, "評価額"), name);
    total += valuation;
    holdings.push(
      checkValuation(
        {
          code,
          name,
          assetType: guessListedType(name),
          depositType: "specific",
          quantity: toQuantity(column(row, "数量"), name),
          unitCost: toNumber(column(row, "取得単価"), name),
          price: toNumber(column(row, "現在値"), name),
        },
        valuation,
      ),
    );
  }

  if (count === undefined || !range || expectedTotal === undefined) {
    throw new HoldingsCsvError("The number or the total of holdings is missing.");
  }
  if (range[0] !== 1 || range[1] !== count || holdings.length !== count) {
    throw new HoldingsCsvError(
      `This file has only ${holdings.length} of ${count} holdings. Export all of them.`,
    );
  }
  // 1行ごとの評価額は端数を切り捨てているので、行数分までの差は許す
  if (Math.abs(total - expectedTotal) > holdings.length) {
    throw new HoldingsCsvError(
      `The total does not match: ${total} (rows) / ${expectedTotal} (file)`,
    );
  }
  return holdings;
}

const NOMURA_DEPOSIT_TYPES: Record<string, FinancialAssetDepositType> = {
  特定: "specific",
  "NISA(成長投資枠)": "nisa_growth",
  "NISA(つみたて投資枠)": "nisa_tsumitate",
};

// 野村證券の預り資産(預り証券)。預り金の表、明細数、明細の順に並ぶ
function parseNomura(rows: string[][]): FinancialAssetSnapshotHolding[] {
  const rangeIndex = rows.findIndex((row) => row[0] === "明細数From");
  const headerIndex = rows.findIndex(
    (row) => row[0] === "商品" && row[1] === "銘柄コード",
  );
  if (rangeIndex < 0 || headerIndex < 0) {
    throw new HoldingsCsvError("The number or the list of holdings is missing.");
  }
  const from = Number(rows[rangeIndex + 1]?.[0]);
  const to = Number(rows[rangeIndex + 1]?.[1]);
  const column = columnReader(rows[headerIndex]!);

  const holdings = rows
    .slice(headerIndex + 1)
    .filter((row) => row.some((cell) => cell))
    .map((row) => {
      const name = column(row, "銘柄名");
      const product = column(row, "商品");
      const isFund = product === "投信";
      if (!isFund && product !== "株式") {
        throw new HoldingsCsvError(
          `This product is not supported: ${product} (${name})`,
        );
      }
      const currency = column(row, "通貨");
      if (currency && !["円", "日本円", "JPY"].includes(currency)) {
        throw new HoldingsCsvError(
          `Only yen is supported: ${currency} (${name})`,
        );
      }
      const deposit = column(row, "預り区分");
      const depositType = NOMURA_DEPOSIT_TYPES[deposit];
      if (!depositType) {
        throw new HoldingsCsvError(
          `This deposit type is not supported: ${deposit} (${name})`,
        );
      }
      return checkValuation(
        {
          code: column(row, "銘柄コード") || undefined,
          name,
          assetType: isFund ? "fund" : guessListedType(name),
          depositType,
          quantity: toQuantity(column(row, "保有数量"), name),
          unitCost: toNumber(column(row, "取得コスト(円)"), name),
          price: toNumber(column(row, isFund ? "参考時価" : "現在値"), name),
          priceDate: isFund ? toDate(column(row, "基準日"), name) : undefined,
        },
        toNumber(column(row, "評価額(円)"), name),
      );
    });

  if (from !== 1 || holdings.length !== to) {
    throw new HoldingsCsvError(
      `This file has ${holdings.length} holdings, but its range is ${from}-${to}. Export all of them.`,
    );
  }
  return holdings;
}

const columnReader = (header: string[]) => (row: string[], name: string) => {
  const index = header.indexOf(name);
  if (index < 0) {
    throw new HoldingsCsvError(`This column is missing: ${name}`);
  }
  return row[index] ?? "";
};

// どちらの CSV にも ETF と個別株の区別がないので、名称で判断する
const guessListedType = (name: string): FinancialAssetType =>
  /ETF|上場投信|上場投資信託/i.test(name) ? "etf" : "stock";

function toNumber(value: string | undefined, name: string): number {
  const text = (value ?? "").replaceAll(",", "");
  if (!/^[+-]?\d+(\.\d+)?$/.test(text)) {
    throw new HoldingsCsvError(`Invalid number: "${value ?? ""}" (${name})`);
  }
  return Number(text);
}

function toQuantity(value: string, name: string): number {
  const quantity = toNumber(value, name);
  if (quantity <= 0) {
    throw new HoldingsCsvError(`Invalid quantity: ${value} (${name})`);
  }
  return quantity;
}

function toDate(value: string, name: string): string {
  const match = value.match(/^(\d{4})\/(\d{2})\/(\d{2})$/);
  if (!match) {
    throw new HoldingsCsvError(`Invalid date: "${value}" (${name})`);
  }
  return `${match[1]}-${match[2]}-${match[3]}`;
}

// 列や単価の単位を取り違えていないかを、CSV の評価額と照合して確かめる
function checkValuation(
  holding: FinancialAssetSnapshotHolding,
  expected: number,
): FinancialAssetSnapshotHolding {
  const actual = calcAmount(holding.quantity, holding.price, holding.assetType);
  if (Math.abs(actual - expected) > 1) {
    throw new HoldingsCsvError(
      `The valuation does not match: ${actual} (calculated) / ${expected} (file) (${holding.name})`,
    );
  }
  return holding;
}

function checkDuplicates(holdings: FinancialAssetSnapshotHolding[]): void {
  if (holdings.length === 0) {
    throw new HoldingsCsvError("This file has no holdings.");
  }
  const seen = new Set<string>();
  for (const { code, name, depositType } of holdings) {
    const key = JSON.stringify([code ?? name, depositType]);
    if (seen.has(key)) {
      throw new HoldingsCsvError(`This holding is duplicated: ${name}`);
    }
    seen.add(key);
  }
}
