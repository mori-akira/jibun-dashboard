import type { Weight } from "~/generated/api/client/api";
import { addDays, subtractMonths } from "./calendar";

export const weightPeriods = ["1M", "3M", "1Y", "All"] as const;
export type WeightPeriod = (typeof weightPeriods)[number];

const PERIOD_MONTHS: Record<Exclude<WeightPeriod, "All">, number> = {
  "1M": 1,
  "3M": 3,
  "1Y": 12,
};

export type WeightSeries = { dates: string[]; values: (number | null)[] };

/**
 * 今日までの期間の体重を、1日ごとの系列にする。記録のない日は null にする。
 * 期間内に記録がなければ、空の系列を返す。
 *
 * @param weights 対象年月日の昇順の記録
 */
export function getWeightSeries(
  weights: Weight[],
  period: WeightPeriod,
  today: string,
): WeightSeries {
  const start =
    period === "All"
      ? (weights[0]?.targetDate ?? today)
      : subtractMonths(today, PERIOD_MONTHS[period]);
  const weightByDate = new Map(weights.map((w) => [w.targetDate, w.weight]));
  const dates: string[] = [];
  for (let date = start; date <= today; date = addDays(date, 1)) {
    dates.push(date);
  }
  const values = dates.map((date) => weightByDate.get(date) ?? null);
  return values.some((value) => value !== null)
    ? { dates, values }
    : { dates: [], values: [] };
}

/**
 * 直前の記録からの増減を、対象年月日ごとに返す。最初の記録は 0 にする。
 *
 * @param weights 対象年月日の昇順の記録
 */
export function getWeightChanges(weights: Weight[]): Map<string, number> {
  return new Map(
    weights.map(({ targetDate, weight }, i) => [
      targetDate,
      weight - (weights[i - 1]?.weight ?? weight),
    ]),
  );
}

export const formatWeight = (weight: number) => weight.toFixed(1);

/** 差を符号付きで表す。丸めて 0 になる場合は ±0.0 にする。 */
export const formatWeightDiff = (diff: number) => {
  const text = formatWeight(Math.abs(diff));
  if (text === "0.0") return "±0.0";
  return `${diff > 0 ? "+" : "-"}${text}`;
};
