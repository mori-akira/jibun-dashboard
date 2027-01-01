const toDate = (date: string) => new Date(`${date}T00:00:00Z`);
const toText = (date: Date) => date.toISOString().slice(0, 10);

/** 日付（yyyy-MM-dd）に日数を足す。 */
export function addDays(date: string, days: number): string {
  const d = toDate(date);
  d.setUTCDate(d.getUTCDate() + days);
  return toText(d);
}

/** 月（yyyy-MM）に月数を足す。 */
export function addMonths(month: string, months: number): string {
  const d = toDate(`${month}-01`);
  d.setUTCMonth(d.getUTCMonth() + months);
  return toText(d).slice(0, 7);
}

/** 日付（yyyy-MM-dd）の指定した月数前の日を返す。その日がない月は末日にする。 */
export function subtractMonths(date: string, months: number): string {
  const month = addMonths(date.slice(0, 7), -months);
  const lastDay = addDays(`${addMonths(month, 1)}-01`, -1);
  const day = `${month}-${date.slice(8)}`;
  return day < lastDay ? day : lastDay;
}

/**
 * 月（yyyy-MM）の日付（yyyy-MM-dd）を、日曜始まりの週ごとに並べる。
 * 前後の月にあたる位置は null にする。
 */
export function getCalendarWeeks(month: string): (string | null)[][] {
  const first = `${month}-01`;
  const end = `${addMonths(month, 1)}-01`;
  const cells: (string | null)[] = Array.from(
    { length: toDate(first).getUTCDay() },
    () => null,
  );
  for (let date = first; date < end; date = addDays(date, 1)) {
    cells.push(date);
  }
  while (cells.length % 7 > 0) {
    cells.push(null);
  }
  return Array.from({ length: cells.length / 7 }, (_, i) =>
    cells.slice(i * 7, (i + 1) * 7),
  );
}
