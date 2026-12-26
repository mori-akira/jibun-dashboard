import { describe, it, expect } from "vitest";
import { formatLocalDate, getLastMonthEnd, getShortMonthLabel } from "./date";

describe("getShortMonthLabel", () => {
  it("1〜12月を英語の短縮表記にする", () => {
    const result = Array.from({ length: 12 }, (_, i) =>
      getShortMonthLabel(i + 1),
    );
    expect(result).toEqual([
      "Jan",
      "Feb",
      "Mar",
      "Apr",
      "May",
      "Jun",
      "Jul",
      "Aug",
      "Sep",
      "Oct",
      "Nov",
      "Dec",
    ]);
  });

  it("範囲外の月は空文字を返す", () => {
    expect(getShortMonthLabel(0)).toBe("");
    expect(getShortMonthLabel(13)).toBe("");
    expect(getShortMonthLabel(-1)).toBe("");
  });

  it("整数以外は空文字を返す", () => {
    expect(getShortMonthLabel(1.5)).toBe("");
    expect(getShortMonthLabel(NaN)).toBe("");
  });
});

describe("formatLocalDate", () => {
  it("ローカルタイムゾーンの yyyy-MM-dd にする", () => {
    expect(formatLocalDate(new Date(2025, 0, 2, 23, 59))).toBe("2025-01-02");
    expect(formatLocalDate(new Date(2025, 11, 31, 0, 0))).toBe("2025-12-31");
  });
});

describe("getLastMonthEnd", () => {
  it("前の月の末日を返す", () => {
    expect(getLastMonthEnd("2026-12-26")).toBe("2026-11-30");
    expect(getLastMonthEnd("2026-01-01")).toBe("2025-12-31");
    expect(getLastMonthEnd("2028-03-31")).toBe("2028-02-29");
  });
});
