import type {
  FinancialAssetAccount,
  FinancialAssetDepositType,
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
