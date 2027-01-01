import { describe, expect, it } from "vitest";
import { getNextReminderTime, validateReminderTimes } from "./reminderTimes";

describe("getNextReminderTime", () => {
  it("使っていない最初の時刻を返す", () => {
    expect(getNextReminderTime([])).toBe("07:00");
    expect(getNextReminderTime(["07:00", "23:00"])).toBe("08:00");
    expect(getNextReminderTime(["08:00", "07:00"])).toBe("09:00");
  });
});

describe("validateReminderTimes", () => {
  it("空の一覧と、重複のない時刻を受け入れる", () => {
    expect(validateReminderTimes([])).toBe(true);
    expect(validateReminderTimes(["23:59", "00:00"])).toBe(true);
  });

  it("未入力の時刻を拒否する", () => {
    expect(validateReminderTimes(["07:00", ""])).toBe(
      "Please enter all times.",
    );
  });

  it("重複を拒否する", () => {
    expect(validateReminderTimes(["07:00", "07:00"])).toBe(
      "Reminder times must not be duplicated.",
    );
  });
});
