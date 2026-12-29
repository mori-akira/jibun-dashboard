import { QUIZ_STATUSES, type QuizStatus } from "./quizStatus";
import type { QuizDirection } from "./vocabularyQuiz";

export type SavedQuizSettings = {
  tagIds: string[];
  direction: QuizDirection;
  statuses: QuizStatus[];
  questionCount: number;
};

export const VOCABULARY_QUIZ_SETTINGS_KEY = "vocabulary-quiz-settings";

export function getCardbookQuizSettingsKey(cardbookId: string): string {
  return `cardbook-quiz-settings:${cardbookId}`;
}

/**
 * 前回のクイズ開始時の設定をローカルストレージから読み込む。
 * 未保存の項目や不正な値の項目は含めない。
 */
export function loadQuizSettings(key: string): Partial<SavedQuizSettings> {
  try {
    const saved = JSON.parse(localStorage.getItem(key) ?? "{}");
    const settings: Partial<SavedQuizSettings> = {};
    if (
      Array.isArray(saved?.tagIds) &&
      saved.tagIds.every((id: unknown) => typeof id === "string")
    ) {
      settings.tagIds = saved.tagIds;
    }
    if (["FRONT_TO_BACK", "BACK_TO_FRONT"].includes(saved?.direction)) {
      settings.direction = saved.direction;
    }
    if (Array.isArray(saved?.statuses)) {
      const statuses = QUIZ_STATUSES.filter((s) => saved.statuses.includes(s));
      if (statuses.length > 0) settings.statuses = statuses;
    }
    if (Number.isInteger(saved?.questionCount) && saved.questionCount > 0) {
      settings.questionCount = saved.questionCount;
    }
    return settings;
  } catch (err) {
    console.warn("Failed to load quiz settings", err);
    return {};
  }
}

/** 保存に失敗してもクイズは続行できるよう、例外は投げない。 */
export function saveQuizSettings(
  key: string,
  settings: Partial<SavedQuizSettings>,
): void {
  try {
    localStorage.setItem(key, JSON.stringify(settings));
  } catch (err) {
    console.warn("Failed to save quiz settings", err);
  }
}
