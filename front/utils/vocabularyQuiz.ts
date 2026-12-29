import type {
  Vocabulary,
  VocabularyQuizHistory,
} from "~/generated/api/client/api";
import {
  countQuizStatuses,
  groupByQuizStatus,
  type QuizStatus,
  type QuizStatusCounts,
} from "./quizStatus";
import { shuffle } from "./rand";

export type QuizDirection = "FRONT_TO_BACK" | "BACK_TO_FRONT";
export type QuizResult = "CORRECT" | "INCORRECT";

function groupVocabularies(
  vocabularies: Vocabulary[],
  histories: VocabularyQuizHistory[],
  tagIds: string[],
  direction: QuizDirection,
) {
  return groupByQuizStatus(
    filterByTags(vocabularies, tagIds),
    histories,
    direction,
    (v) => v.vocabularyId,
    (a) => a.vocabularyId,
  );
}

/** 選択したグループの中からランダムに選ぶ。グループ間の優先順位はない。 */
export function selectQuizVocabularies(
  vocabularies: Vocabulary[],
  histories: VocabularyQuizHistory[],
  tagIds: string[],
  questionCount: number,
  direction: QuizDirection,
  statuses: QuizStatus[],
): Vocabulary[] {
  const groups = groupVocabularies(vocabularies, histories, tagIds, direction);
  return shuffle(statuses.flatMap((s) => groups[s])).slice(0, questionCount);
}

export function getQuizStatusCounts(
  vocabularies: Vocabulary[],
  histories: VocabularyQuizHistory[],
  tagIds: string[],
  direction: QuizDirection,
): QuizStatusCounts {
  return countQuizStatuses(
    groupVocabularies(vocabularies, histories, tagIds, direction),
  );
}

function filterByTags(
  vocabularies: Vocabulary[],
  tagIds: string[],
): Vocabulary[] {
  if (tagIds.length === 0) return vocabularies;
  return vocabularies.filter((v) =>
    Array.from(v.tags ?? []).some((t) =>
      tagIds.includes(t.vocabularyTagId ?? ""),
    ),
  );
}

export function getScopeCount(
  vocabularies: Vocabulary[],
  tagIds: string[],
): number {
  return filterByTags(vocabularies, tagIds).length;
}

export function getCountOptions(scopeCount: number): number[] {
  const options: number[] = [];
  for (let i = 5; i <= scopeCount; i += 5) options.push(i);
  if (options.length === 0 && scopeCount > 0) options.push(scopeCount);
  else if (scopeCount % 5 !== 0 && scopeCount > 0) options.push(scopeCount);
  return options;
}

export function getDirectionLabel(direction: QuizDirection): string {
  return direction === "FRONT_TO_BACK"
    ? "Name → Description"
    : "Description → Name";
}

/**
 * 指定ボキャブラリーの直近の回答結果を取得する（方向は問わない）。
 * 戻り値は古い順（左から古い→右が最新）で、最大 limit 件。
 */
export function getRecentQuizResults(
  histories: VocabularyQuizHistory[],
  vocabularyId: string,
  limit = 5,
): QuizResult[] {
  const sorted = [...histories].sort(
    (a, b) =>
      new Date(b.answeredAt!).getTime() - new Date(a.answeredAt!).getTime(),
  );
  const results: QuizResult[] = [];
  for (const h of sorted) {
    for (const answer of h.answers ?? []) {
      if (answer.vocabularyId !== vocabularyId) continue;
      results.push(answer.result as QuizResult);
      if (results.length >= limit) return results.reverse();
    }
  }
  return results.reverse();
}
