import { describe, it, expect } from "vitest";
import { QUIZ_STATUSES, type QuizStatus } from "./quizStatus";
import {
  selectQuizVocabularies,
  getQuizStatusCounts,
  getScopeCount,
  getCountOptions,
  getRecentQuizResults,
} from "./vocabularyQuiz";
import type {
  Vocabulary,
  VocabularyQuizHistory,
} from "~/generated/api/client/api";

// --- helpers ---

const tag = (id: string) => ({
  vocabularyTagId: id,
  vocabularyTag: `tag-${id}`,
  order: 0,
});

const vocab = (id: string, tagIds: string[] = []): Vocabulary => ({
  vocabularyId: id,
  name: `name-${id}`,
  description: `desc-${id}`,
  tags: new Set(tagIds.map(tag)),
});

const history = (
  answeredAt: string,
  direction: "FRONT_TO_BACK" | "BACK_TO_FRONT",
  answers: { vocabularyId: string; result: "CORRECT" | "INCORRECT" }[],
): VocabularyQuizHistory => ({
  quizHistoryId: `hist-${answeredAt}`,
  answeredAt,
  direction,
  questionCount: answers.length,
  correctCount: answers.filter((a) => a.result === "CORRECT").length,
  incorrectCount: answers.filter((a) => a.result === "INCORRECT").length,
  answers,
});

// --- getScopeCount ---

describe("getScopeCount", () => {
  const vocabs = [
    vocab("1", ["a"]),
    vocab("2", ["b"]),
    vocab("3", ["a", "b"]),
    vocab("4"),
  ];

  it("tagIds が空のとき全件を返す", () => {
    expect(getScopeCount(vocabs, [])).toBe(4);
  });

  it("指定タグに一致するボキャブラリー数を返す", () => {
    expect(getScopeCount(vocabs, ["a"])).toBe(2);
  });

  it("複数タグ指定時はいずれかに一致すれば含む", () => {
    expect(getScopeCount(vocabs, ["a", "b"])).toBe(3);
  });

  it("一致しないタグを指定すると 0 を返す", () => {
    expect(getScopeCount(vocabs, ["z"])).toBe(0);
  });

  it("ボキャブラリーが空のとき 0 を返す", () => {
    expect(getScopeCount([], ["a"])).toBe(0);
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

// --- selectQuizVocabularies ---

describe("selectQuizVocabularies", () => {
  const v1 = vocab("1", ["a"]);
  const v2 = vocab("2", ["b"]);
  const v3 = vocab("3", ["a", "b"]);
  const v4 = vocab("4");
  const allVocabs = [v1, v2, v3, v4];

  it("questionCount 分だけ返す", () => {
    const result = selectQuizVocabularies(
      allVocabs,
      [],
      [],
      2,
      "FRONT_TO_BACK",
      [...QUIZ_STATUSES],
    );
    expect(result).toHaveLength(2);
  });

  it("tagIds 指定でスコープを絞る", () => {
    const result = selectQuizVocabularies(
      allVocabs,
      [],
      ["a"],
      10,
      "FRONT_TO_BACK",
      [...QUIZ_STATUSES],
    );
    expect(result.every((v) => ["1", "3"].includes(v.vocabularyId!))).toBe(
      true,
    );
    expect(result).toHaveLength(2);
  });

  it("questionCount がスコープ数より多い場合はスコープ数を上限にする", () => {
    const result = selectQuizVocabularies(
      allVocabs,
      [],
      [],
      100,
      "FRONT_TO_BACK",
      [...QUIZ_STATUSES],
    );
    expect(result).toHaveLength(allVocabs.length);
  });

  const hist = history("2024-01-01T00:00:00Z", "FRONT_TO_BACK", [
    { vocabularyId: "1", result: "INCORRECT" },
    { vocabularyId: "2", result: "CORRECT" },
  ]);
  const idsOf = (statuses: QuizStatus[], histories = [hist]) =>
    selectQuizVocabularies(
      allVocabs,
      histories,
      [],
      10,
      "FRONT_TO_BACK",
      statuses,
    )
      .map((x) => x.vocabularyId)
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
          selectQuizVocabularies(allVocabs, [hist], [], 1, "FRONT_TO_BACK", [
            ...QUIZ_STATUSES,
          ])[0]?.vocabularyId,
      ),
    );
    expect([...picked].sort()).toEqual(["1", "2", "3", "4"]);
  });

  it("direction が異なる履歴は無視し、最新の結果を使う", () => {
    const newer = history("2024-06-01T00:00:00Z", "FRONT_TO_BACK", [
      { vocabularyId: "1", result: "CORRECT" },
    ]);
    const other = history("2024-07-01T00:00:00Z", "BACK_TO_FRONT", [
      { vocabularyId: "3", result: "CORRECT" },
    ]);
    expect(idsOf(["CORRECT"], [hist, newer, other])).toEqual(["1", "2"]);
    expect(idsOf(["UNANSWERED"], [hist, newer, other])).toEqual(["3", "4"]);
  });

  it("ボキャブラリーが空のとき空配列を返す", () => {
    expect(
      selectQuizVocabularies([], [], [], 5, "FRONT_TO_BACK", [
        ...QUIZ_STATUSES,
      ]),
    ).toEqual([]);
  });
});

// --- getQuizStatusCounts ---

describe("getQuizStatusCounts", () => {
  const vocabs = [
    vocab("1", ["a"]),
    vocab("2", ["a"]),
    vocab("3", ["b"]),
    vocab("4"),
  ];
  const histories = [
    history("2024-01-01T00:00:00Z", "FRONT_TO_BACK", [
      { vocabularyId: "1", result: "INCORRECT" },
      { vocabularyId: "3", result: "INCORRECT" },
    ]),
    history("2024-06-01T00:00:00Z", "FRONT_TO_BACK", [
      { vocabularyId: "1", result: "CORRECT" },
      { vocabularyId: "deleted", result: "CORRECT" },
    ]),
    history("2024-07-01T00:00:00Z", "BACK_TO_FRONT", [
      { vocabularyId: "2", result: "INCORRECT" },
    ]),
  ];

  it("対象方向の最新の結果で数え、削除済みのボキャブラリーは含めない", () => {
    expect(getQuizStatusCounts(vocabs, histories, [], "FRONT_TO_BACK")).toEqual(
      { UNANSWERED: 2, INCORRECT: 1, CORRECT: 1 },
    );
    expect(getQuizStatusCounts(vocabs, histories, [], "BACK_TO_FRONT")).toEqual(
      { UNANSWERED: 3, INCORRECT: 1, CORRECT: 0 },
    );
  });

  it("tagIds 指定でスコープを絞る", () => {
    expect(
      getQuizStatusCounts(vocabs, histories, ["a"], "FRONT_TO_BACK"),
    ).toEqual({ UNANSWERED: 1, INCORRECT: 0, CORRECT: 1 });
  });
});

// --- getRecentQuizResults ---

describe("getRecentQuizResults", () => {
  it("回答履歴がないとき空配列を返す", () => {
    expect(getRecentQuizResults([], "1")).toEqual([]);
  });

  it("対象ボキャブラリーの結果のみを古い順に返す（方向は問わない）", () => {
    const histories = [
      history("2025-01-03T00:00:00Z", "BACK_TO_FRONT", [
        { vocabularyId: "1", result: "INCORRECT" },
      ]),
      history("2025-01-01T00:00:00Z", "FRONT_TO_BACK", [
        { vocabularyId: "1", result: "CORRECT" },
        { vocabularyId: "2", result: "INCORRECT" },
      ]),
      history("2025-01-02T00:00:00Z", "FRONT_TO_BACK", [
        { vocabularyId: "2", result: "CORRECT" },
      ]),
    ];
    expect(getRecentQuizResults(histories, "1")).toEqual([
      "CORRECT",
      "INCORRECT",
    ]);
  });

  it("最新 limit 件のみを返す", () => {
    const histories = [1, 2, 3, 4, 5, 6, 7].map((d) =>
      history(`2025-01-0${d}T00:00:00Z`, "FRONT_TO_BACK", [
        { vocabularyId: "1", result: d % 2 === 0 ? "CORRECT" : "INCORRECT" },
      ]),
    );
    // 最新 5 件 = 3〜7 日、古い順
    expect(getRecentQuizResults(histories, "1")).toEqual([
      "INCORRECT",
      "CORRECT",
      "INCORRECT",
      "CORRECT",
      "INCORRECT",
    ]);
  });
});
