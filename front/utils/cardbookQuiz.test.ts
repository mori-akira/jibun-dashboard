import { describe, it, expect } from "vitest";
import { QUIZ_STATUSES, type QuizStatus } from "./quizStatus";
import {
  selectQuizCards,
  getCardbookQuizStatusCounts,
  getCardbookScopeCount,
} from "./cardbookQuiz";
import { getCountOptions } from "./vocabularyQuiz";
import type {
  CardbookCard,
  CardbookQuizHistory,
} from "~/generated/api/client/api";

// --- helpers ---

const card = (id: string): CardbookCard => ({
  cardId: id,
  front: `front-${id}`,
  back: `back-${id}`,
  cardbookId: "book-1",
  createdDateTime: `2024-01-0${id}T00:00:00Z`,
});

const history = (
  answeredAt: string,
  direction: "FRONT_TO_BACK" | "BACK_TO_FRONT",
  answers: { cardId: string; result: "CORRECT" | "INCORRECT" }[],
): CardbookQuizHistory => ({
  quizHistoryId: `hist-${answeredAt}`,
  cardbookId: "book-1",
  answeredAt,
  direction,
  questionCount: answers.length,
  correctCount: answers.filter((a) => a.result === "CORRECT").length,
  incorrectCount: answers.filter((a) => a.result === "INCORRECT").length,
  answers,
});

// --- getCardbookQuizStatusCounts ---

describe("getCardbookQuizStatusCounts", () => {
  it("対象方向の最新の結果で数え、削除済みのカードは含めない", () => {
    const cards = [card("1"), card("2"), card("3")];
    const histories = [
      history("2024-01-01T00:00:00Z", "FRONT_TO_BACK", [
        { cardId: "1", result: "INCORRECT" },
        { cardId: "2", result: "INCORRECT" },
      ]),
      history("2024-06-01T00:00:00Z", "FRONT_TO_BACK", [
        { cardId: "1", result: "CORRECT" },
        { cardId: "deleted", result: "CORRECT" },
      ]),
    ];
    expect(
      getCardbookQuizStatusCounts(cards, histories, "FRONT_TO_BACK"),
    ).toEqual({ UNANSWERED: 1, INCORRECT: 1, CORRECT: 1 });
    expect(
      getCardbookQuizStatusCounts(cards, histories, "BACK_TO_FRONT"),
    ).toEqual({ UNANSWERED: 3, INCORRECT: 0, CORRECT: 0 });
  });
});

// --- getCardbookScopeCount ---

describe("getCardbookScopeCount", () => {
  it("カード数をそのまま返す", () => {
    expect(getCardbookScopeCount([card("1"), card("2"), card("3")])).toBe(3);
  });

  it("カードが空のとき 0 を返す", () => {
    expect(getCardbookScopeCount([])).toBe(0);
  });
});

// --- getCountOptions ---

describe("getCountOptions", () => {
  it("scopeCount が 0 のとき空配列を返す", () => {
    expect(getCountOptions(0)).toEqual([]);
  });

  it("scopeCount が 5 未満のとき scopeCount 自体を返す", () => {
    expect(getCountOptions(3)).toEqual([3]);
    expect(getCountOptions(4)).toEqual([4]);
  });

  it("scopeCount がちょうど 5 のとき [5] を返す", () => {
    expect(getCountOptions(5)).toEqual([5]);
  });

  it("5 刻みのオプションを返す", () => {
    expect(getCountOptions(15)).toEqual([5, 10, 15]);
  });

  it("5 の倍数でない scopeCount は最後に余り分を含む", () => {
    expect(getCountOptions(12)).toEqual([5, 10, 12]);
  });
});

// --- selectQuizCards ---

describe("selectQuizCards", () => {
  const c1 = card("1");
  const c2 = card("2");
  const c3 = card("3");
  const c4 = card("4");
  const allCards = [c1, c2, c3, c4];

  it("questionCount 分だけ返す", () => {
    const result = selectQuizCards(allCards, [], 2, "FRONT_TO_BACK", [
      ...QUIZ_STATUSES,
    ]);
    expect(result).toHaveLength(2);
  });

  it("questionCount がカード数より多い場合はカード数を上限にする", () => {
    const result = selectQuizCards(allCards, [], 100, "FRONT_TO_BACK", [
      ...QUIZ_STATUSES,
    ]);
    expect(result).toHaveLength(allCards.length);
  });

  const hist = history("2024-01-01T00:00:00Z", "FRONT_TO_BACK", [
    { cardId: "1", result: "INCORRECT" },
    { cardId: "2", result: "CORRECT" },
  ]);
  const idsOf = (statuses: QuizStatus[], histories = [hist]) =>
    selectQuizCards(allCards, histories, 10, "FRONT_TO_BACK", statuses)
      .map((x) => x.cardId)
      .sort();

  it("選択したグループだけを対象にする", () => {
    expect(idsOf(["UNANSWERED"])).toEqual(["3", "4"]);
    expect(idsOf(["INCORRECT"])).toEqual(["1"]);
    expect(idsOf(["INCORRECT", "CORRECT"])).toEqual(["1", "2"]);
    expect(idsOf([...QUIZ_STATUSES])).toEqual(["1", "2", "3", "4"]);
    expect(idsOf([])).toEqual([]);
  });

  it("グループ間に優先順位をつけない", () => {
    // 1 問だけの出題を繰り返すと、どのグループからも選ばれる
    const picked = new Set(
      Array.from(
        { length: 300 },
        () =>
          selectQuizCards(allCards, [hist], 1, "FRONT_TO_BACK", [
            ...QUIZ_STATUSES,
          ])[0]?.cardId,
      ),
    );
    expect([...picked].sort()).toEqual(["1", "2", "3", "4"]);
  });

  it("direction が異なる履歴は無視し、最新の結果を使う", () => {
    const newer = history("2024-06-01T00:00:00Z", "FRONT_TO_BACK", [
      { cardId: "1", result: "CORRECT" },
    ]);
    const other = history("2024-07-01T00:00:00Z", "BACK_TO_FRONT", [
      { cardId: "3", result: "CORRECT" },
    ]);
    expect(idsOf(["CORRECT"], [hist, newer, other])).toEqual(["1", "2"]);
    expect(idsOf(["UNANSWERED"], [hist, newer, other])).toEqual(["3", "4"]);
  });

  it("カードが空のとき空配列を返す", () => {
    expect(
      selectQuizCards([], [], 5, "FRONT_TO_BACK", [...QUIZ_STATUSES]),
    ).toEqual([]);
  });
});
