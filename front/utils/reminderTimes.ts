export const MAX_REMINDER_TIMES = 5;

/** 追加する時刻の初期値。7時から1時間ずつ進めて、まだ使っていない最初の時刻にする。 */
export function getNextReminderTime(times: string[]): string {
  for (let i = 0; i < 24; i++) {
    const time = `${String((7 + i) % 24).padStart(2, "0")}:00`;
    if (!times.includes(time)) {
      return time;
    }
  }
  return "07:00";
}

/** リマインダー時刻の検証。問題があればメッセージを返す。 */
export function validateReminderTimes(times: string[]): true | string {
  if (times.some((time) => !/^([01]\d|2[0-3]):[0-5]\d$/.test(time))) {
    return "Please enter all times.";
  }
  if (new Set(times).size !== times.length) {
    return "Reminder times must not be duplicated.";
  }
  return true;
}
