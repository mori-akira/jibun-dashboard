import type { QuizDirection, QuizResult } from "./vocabularyQuiz";

/** 対象方向の最新の回答結果による分類。 */
export type QuizStatus = "UNANSWERED" | "INCORRECT" | "CORRECT";
export type QuizStatusCounts = Record<QuizStatus, number>;

export const QUIZ_STATUSES: readonly QuizStatus[] = [
  "UNANSWERED",
  "INCORRECT",
  "CORRECT",
];

type QuizHistoryLike = {
  answeredAt?: string;
  direction?: string;
  answers?: { result?: string }[];
};

/** 対象方向の最新の回答結果で items を分類する。 */
export function groupByQuizStatus<T, H extends QuizHistoryLike>(
  items: T[],
  histories: H[],
  direction: QuizDirection,
  getItemId: (item: T) => string | undefined,
  getAnswerId: (
    answer: NonNullable<H["answers"]>[number],
  ) => string | undefined,
): Record<QuizStatus, T[]> {
  const latestResultMap = new Map<string, QuizResult>();
  const sorted = [...histories].sort(
    (a, b) =>
      new Date(b.answeredAt!).getTime() - new Date(a.answeredAt!).getTime(),
  );
  for (const h of sorted) {
    if (h.direction !== direction) continue;
    for (const answer of h.answers ?? []) {
      const id = getAnswerId(answer) ?? "";
      if (!latestResultMap.has(id)) {
        latestResultMap.set(id, answer.result as QuizResult);
      }
    }
  }

  const groups: Record<QuizStatus, T[]> = {
    UNANSWERED: [],
    INCORRECT: [],
    CORRECT: [],
  };
  for (const item of items) {
    groups[latestResultMap.get(getItemId(item) ?? "") ?? "UNANSWERED"].push(
      item,
    );
  }
  return groups;
}

export function countQuizStatuses(
  groups: Record<QuizStatus, unknown[]>,
): QuizStatusCounts {
  return {
    UNANSWERED: groups.UNANSWERED.length,
    INCORRECT: groups.INCORRECT.length,
    CORRECT: groups.CORRECT.length,
  };
}

export function sumQuizStatusCounts(
  counts: QuizStatusCounts,
  statuses: QuizStatus[],
): number {
  return statuses.reduce((sum, s) => sum + counts[s], 0);
}

/** 選択を切り替える。戻り値は常に QUIZ_STATUSES の順。 */
export function toggleQuizStatus(
  statuses: QuizStatus[],
  status: QuizStatus,
): QuizStatus[] {
  return QUIZ_STATUSES.filter((s) => statuses.includes(s) !== (s === status));
}
