import { describe, expect, it } from "vitest";
import {
  addDays,
  addMonths,
  getCalendarWeeks,
  subtractMonths,
} from "./calendar";

describe("addDays", () => {
  it("月と年をまたぐ", () => {
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2024-03-01", -1)).toBe("2024-02-29");
  });
});

describe("addMonths", () => {
  it("年をまたぐ", () => {
    expect(addMonths("2026-12", 1)).toBe("2027-01");
    expect(addMonths("2027-01", -1)).toBe("2026-12");
  });
});

describe("subtractMonths", () => {
  it("同じ日を返す", () => {
    expect(subtractMonths("2027-01-15", 1)).toBe("2026-12-15");
    expect(subtractMonths("2027-01-15", 12)).toBe("2026-01-15");
  });

  it("同じ日がない月は末日にする", () => {
    expect(subtractMonths("2026-03-31", 1)).toBe("2026-02-28");
    expect(subtractMonths("2024-02-29", 12)).toBe("2023-02-28");
  });
});

describe("getCalendarWeeks", () => {
  it("日曜始まりで、前後の月の位置を空にする", () => {
    const weeks = getCalendarWeeks("2027-01");
    expect(weeks).toHaveLength(6);
    expect(weeks[0]).toEqual([
      null,
      null,
      null,
      null,
      null,
      "2027-01-01",
      "2027-01-02",
    ]);
    expect(weeks[5]?.slice(0, 2)).toEqual(["2027-01-31", null]);
  });

  it("日曜に始まる月は、最初の週に空きがない", () => {
    const weeks = getCalendarWeeks("2026-03");
    expect(weeks).toHaveLength(5);
    expect(weeks[0]?.[0]).toBe("2026-03-01");
    expect(weeks[4]?.slice(0, 4)).toEqual([
      "2026-03-29",
      "2026-03-30",
      "2026-03-31",
      null,
    ]);
  });

  it("ちょうど4週の月に空の週を足さない", () => {
    const weeks = getCalendarWeeks("2026-02");
    expect(weeks).toHaveLength(4);
    expect(weeks.flat()).not.toContain(null);
  });
});
