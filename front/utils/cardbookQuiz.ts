import type {
  CardbookCard,
  CardbookQuizHistory,
} from "~/generated/api/client/api";
import {
  countQuizStatuses,
  groupByQuizStatus,
  type QuizStatus,
  type QuizStatusCounts,
} from "./quizStatus";
import { shuffle } from "./rand";
import type { QuizDirection } from "./vocabularyQuiz";

function groupCards(
  cards: CardbookCard[],
  histories: CardbookQuizHistory[],
  direction: QuizDirection,
) {
  return groupByQuizStatus(
    cards,
    histories,
    direction,
    (c) => c.cardId,
    (a) => a.cardId,
  );
}

/** 選択したグループの中からランダムに選ぶ。グループ間の優先順位はない。 */
export function selectQuizCards(
  cards: CardbookCard[],
  histories: CardbookQuizHistory[],
  questionCount: number,
  direction: QuizDirection,
  statuses: QuizStatus[],
): CardbookCard[] {
  const groups = groupCards(cards, histories, direction);
  return shuffle(statuses.flatMap((s) => groups[s])).slice(0, questionCount);
}

export function getCardbookQuizStatusCounts(
  cards: CardbookCard[],
  histories: CardbookQuizHistory[],
  direction: QuizDirection,
): QuizStatusCounts {
  return countQuizStatuses(groupCards(cards, histories, direction));
}

export function getCardbookScopeCount(cards: CardbookCard[]): number {
  return cards.length;
}

export function getCardbookDirectionLabel(direction: QuizDirection): string {
  return direction === "FRONT_TO_BACK" ? "Front → Back" : "Back → Front";
}
