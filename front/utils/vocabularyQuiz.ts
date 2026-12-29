import type {
  Vocabulary,
  VocabularyQuizHistory,
} from "~/generated/api/client/api";
import { shuffle } from "./rand";

export type QuizDirection = "FRONT_TO_BACK" | "BACK_TO_FRONT";
export type QuizResult = "CORRECT" | "INCORRECT";

export type QuizStatusCounts = {
  unanswered: number;
  incorrect: number;
  correct: number;
};

/**
 * タグで絞り込んだボキャブラリーを、対象方向の最新の回答結果で分類する。
 */
function classifyVocabularies(
  vocabularies: Vocabulary[],
  histories: VocabularyQuizHistory[],
  tagIds: string[],
  direction: QuizDirection,
) {
  const scoped =
    tagIds.length === 0
      ? vocabularies
      : vocabularies.filter((v) =>
          Array.from(v.tags ?? []).some((t) =>
            tagIds.includes(t.vocabularyTagId ?? ""),
          ),
        );

  // 対象方向の最新回答結果をボキャブラリーIDごとに取得
  const latestResultMap = new Map<string, QuizResult>();
  const sorted = [...histories].sort(
    (a, b) =>
      new Date(b.answeredAt!).getTime() - new Date(a.answeredAt!).getTime(),
  );
  for (const h of sorted) {
    if (h.direction !== direction) continue;
    for (const answer of h.answers ?? []) {
      const id = answer.vocabularyId ?? "";
      if (!latestResultMap.has(id)) {
        latestResultMap.set(id, answer.result as QuizResult);
      }
    }
  }

  const neverAnswered: Vocabulary[] = [];
  const incorrect: Vocabulary[] = [];
  const correct: Vocabulary[] = [];

  for (const vocab of scoped) {
    const latest = latestResultMap.get(vocab.vocabularyId ?? "");
    if (!latest) neverAnswered.push(vocab);
    else if (latest === "INCORRECT") incorrect.push(vocab);
    else correct.push(vocab);
  }

  return { neverAnswered, incorrect, correct };
}

export function selectQuizVocabularies(
  vocabularies: Vocabulary[],
  histories: VocabularyQuizHistory[],
  tagIds: string[],
  questionCount: number,
  direction: QuizDirection,
): Vocabulary[] {
  const { neverAnswered, incorrect, correct } = classifyVocabularies(
    vocabularies,
    histories,
    tagIds,
    direction,
  );
  return [
    ...shuffle(neverAnswered),
    ...shuffle(incorrect),
    ...shuffle(correct),
  ].slice(0, questionCount);
}

export function getQuizStatusCounts(
  vocabularies: Vocabulary[],
  histories: VocabularyQuizHistory[],
  tagIds: string[],
  direction: QuizDirection,
): QuizStatusCounts {
  const { neverAnswered, incorrect, correct } = classifyVocabularies(
    vocabularies,
    histories,
    tagIds,
    direction,
  );
  return {
    unanswered: neverAnswered.length,
    incorrect: incorrect.length,
    correct: correct.length,
  };
}

export function getScopeCount(
  vocabularies: Vocabulary[],
  tagIds: string[],
): number {
  if (tagIds.length === 0) return vocabularies.length;
  return vocabularies.filter((v) =>
    Array.from(v.tags ?? []).some((t) =>
      tagIds.includes(t.vocabularyTagId ?? ""),
    ),
  ).length;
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
