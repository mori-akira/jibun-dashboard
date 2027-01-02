import { describe, expect, it } from "vitest";
import {
  formatWeight,
  formatWeightDiff,
  getWeightChanges,
  getWeightSeries,
} from "./weight";

const weights = [
  { targetDate: "2025-06-01", weight: 70 },
  { targetDate: "2026-12-30", weight: 65.5 },
  { targetDate: "2027-01-01", weight: 66.2 },
];

describe("getWeightSeries", () => {
  it("期間の初日から今日まで、記録のない日を null で埋める", () => {
    const { dates, values } = getWeightSeries(weights, "1M", "2027-01-02");
    expect(dates).toHaveLength(32);
    expect(dates[0]).toBe("2026-12-02");
    expect(dates.at(-1)).toBe("2027-01-02");
    expect(values.slice(-4)).toEqual([65.5, null, 66.2, null]);
    expect(values.slice(0, -4).every((v) => v === null)).toBe(true);
  });

  it("All は最初の記録から始まる", () => {
    const { dates, values } = getWeightSeries(weights, "All", "2027-01-01");
    expect(dates[0]).toBe("2025-06-01");
    expect(values[0]).toBe(70);
  });

  it("期間内に記録がなければ空にする", () => {
    const empty = { dates: [], values: [] };
    expect(getWeightSeries(weights.slice(0, 1), "1Y", "2027-01-01")).toEqual(
      empty,
    );
    expect(getWeightSeries([], "All", "2027-01-01")).toEqual(empty);
  });
});

describe("getWeightChanges", () => {
  it("間が空いていても、直前の記録と比べる", () => {
    const changes = getWeightChanges([
      ...weights,
      { targetDate: "2027-01-02", weight: 66.2 },
    ]);
    expect(changes.get("2025-06-01")).toBe(0);
    expect(changes.get("2026-12-30")).toBeLessThan(0);
    expect(changes.get("2027-01-01")).toBeGreaterThan(0);
    expect(changes.get("2027-01-02")).toBe(0);
    expect(changes.has("2026-12-31")).toBe(false);
  });
});

describe("formatWeight", () => {
  it("小数第1位まで表示する", () => {
    expect(formatWeight(66)).toBe("66.0");
    expect(formatWeight(65.8)).toBe("65.8");
  });
});

describe("formatWeightDiff", () => {
  it("符号を付けて小数第1位まで表す", () => {
    expect(formatWeightDiff(66.2 - 60)).toBe("+6.2");
    expect(formatWeightDiff(59.5 - 60)).toBe("-0.5");
  });

  it("差がなければ ±0.0 にする", () => {
    expect(formatWeightDiff(0)).toBe("±0.0");
    expect(formatWeightDiff(-0.00001)).toBe("±0.0");
  });
});
