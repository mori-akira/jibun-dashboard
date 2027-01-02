import type {
  Vocabulary,
  VocabularyQuizHistoryBaseDirectionEnum,
  VocabularyQuizHistoryAnswerResultEnum,
} from "~/generated/api/client/api";
import { useCommonStore } from "~/stores/common";
import { useVocabularyStore } from "~/stores/vocabulary";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { getErrorMessage } from "~/utils/error";
import {
  getCountOptions,
  type QuizDirection,
  type QuizResult,
} from "~/utils/quiz";
import {
  selectQuizVocabularies,
  getQuizStatusCounts,
  getScopeCount,
} from "~/utils/vocabularyQuiz";
import {
  VOCABULARY_QUIZ_SETTINGS_KEY,
  loadQuizSettings,
  saveQuizSettings,
} from "~/utils/quizSettings";
import {
  QUIZ_STATUSES,
  sumQuizStatusCounts,
  toggleQuizStatus,
  type QuizStatus,
} from "~/utils/quizStatus";

export type QuizPhase = "settings" | "quiz" | "complete";
export type CardState = {
  vocabulary: Vocabulary;
  flipped: boolean;
  result: QuizResult | null;
};

export function useVocabularyQuiz(historyPath = "/vocabulary/quiz/history") {
  const commonStore = useCommonStore();
  const vocabularyStore = useVocabularyStore();
  const { isLoading, withLoading } = useLoadingQueue();

  const phase = ref<QuizPhase>("settings");
  const savedSettings = loadQuizSettings(VOCABULARY_QUIZ_SETTINGS_KEY);
  const selectedTagIds = ref<string[]>(savedSettings.tagIds ?? []);
  const direction = ref<QuizDirection>(
    savedSettings.direction ?? "FRONT_TO_BACK",
  );
  const selectedStatuses = ref<QuizStatus[]>(
    savedSettings.statuses ?? [...QUIZ_STATUSES],
  );
  const questionCount = ref(savedSettings.questionCount ?? 5);
  const cards = ref<CardState[]>([]);
  const currentIndex = ref(0);
  const submitted = ref(false);

  // 履歴の取得前や取得失敗時に全件を未回答と表示しないよう、未取得なら null にする
  const statusCounts = computed(() =>
    vocabularyStore.vocabularies && vocabularyStore.quizHistories
      ? getQuizStatusCounts(
          vocabularyStore.vocabularies,
          vocabularyStore.quizHistories,
          selectedTagIds.value,
          direction.value,
        )
      : null,
  );

  // 内訳が分からない間は絞り込みようがないため、全グループを対象にする
  const targetStatuses = computed(() =>
    statusCounts.value ? selectedStatuses.value : [...QUIZ_STATUSES],
  );

  const scopeCount = computed(() =>
    statusCounts.value
      ? sumQuizStatusCounts(statusCounts.value, targetStatuses.value)
      : getScopeCount(vocabularyStore.vocabularies ?? [], selectedTagIds.value),
  );

  const countOptions = computed(() => getCountOptions(scopeCount.value));

  watch(countOptions, (opts: number[]) => {
    if (opts.length > 0 && !opts.includes(questionCount.value)) {
      questionCount.value = opts[opts.length - 1]!;
    }
  });

  const currentCard = computed(() => cards.value[currentIndex.value]!);
  const allAnswered = computed(() =>
    cards.value.every((c: CardState) => c.result !== null),
  );
  const correctCount = computed(
    () => cards.value.filter((c: CardState) => c.result === "CORRECT").length,
  );

  const frontText = computed(() => {
    const vocab = currentCard.value?.vocabulary;
    return direction.value === "FRONT_TO_BACK"
      ? vocab?.name ?? ""
      : vocab?.description ?? "";
  });

  const backText = computed(() => {
    const vocab = currentCard.value?.vocabulary;
    return direction.value === "FRONT_TO_BACK"
      ? vocab?.description ?? ""
      : vocab?.name ?? "";
  });

  async function init() {
    await withLoading(async () => {
      try {
        await Promise.all([
          vocabularyStore.fetchVocabularies(),
          vocabularyStore.fetchVocabularyTags(),
          vocabularyStore.fetchQuizHistories(),
        ]);
        // 前回の設定に残っている削除済みのタグを外す
        const tagIds = new Set(
          vocabularyStore.vocabularyTags?.map((t) => t.vocabularyTagId),
        );
        selectedTagIds.value = selectedTagIds.value.filter((id) =>
          tagIds.has(id),
        );
      } catch (err) {
        console.error(err);
        commonStore.addErrorMessage(getErrorMessage(err));
      }
    });
  }

  function onClickTag(tagId: string) {
    const idx = selectedTagIds.value.indexOf(tagId);
    if (idx >= 0) selectedTagIds.value.splice(idx, 1);
    else selectedTagIds.value.push(tagId);
  }

  function onClickStatus(status: QuizStatus) {
    selectedStatuses.value = toggleQuizStatus(selectedStatuses.value, status);
  }

  function onStartQuiz() {
    saveQuizSettings(VOCABULARY_QUIZ_SETTINGS_KEY, {
      tagIds: selectedTagIds.value,
      direction: direction.value,
      statuses: selectedStatuses.value,
      questionCount: questionCount.value,
    });
    const selected = selectQuizVocabularies(
      vocabularyStore.vocabularies ?? [],
      vocabularyStore.quizHistories ?? [],
      selectedTagIds.value,
      questionCount.value,
      direction.value,
      targetStatuses.value,
    );
    cards.value = selected.map((v) => ({
      vocabulary: v,
      flipped: false,
      result: null,
    }));
    currentIndex.value = 0;
    submitted.value = false;
    phase.value = "quiz";
  }

  function onFlipCard() {
    if (currentCard.value) {
      currentCard.value.flipped = !currentCard.value.flipped;
    }
  }

  function onAnswer(result: QuizResult) {
    if (currentCard.value) {
      currentCard.value.result = result;
    }
  }

  function onNext() {
    if (currentIndex.value < cards.value.length - 1) {
      currentIndex.value++;
    }
  }

  function onPrev() {
    if (currentIndex.value > 0) {
      currentIndex.value--;
    }
  }

  function onComplete() {
    phase.value = "complete";
  }

  async function onSubmit() {
    if (submitted.value) return;
    await withLoading(async () => {
      try {
        await vocabularyStore.postQuizHistory({
          tagIds:
            selectedTagIds.value.length > 0 ? selectedTagIds.value : undefined,
          questionCount: cards.value.length,
          direction: direction.value as VocabularyQuizHistoryBaseDirectionEnum,
          answers: cards.value.map((c: CardState) => ({
            vocabularyId: c.vocabulary.vocabularyId!,
            result: c.result as VocabularyQuizHistoryAnswerResultEnum,
          })),
        });
        submitted.value = true;
        await vocabularyStore.fetchQuizHistories();
        await navigateTo(historyPath);
      } catch (err) {
        console.error(err);
        commonStore.addErrorMessage(getErrorMessage(err));
      }
    });
  }

  return {
    // state
    phase,
    selectedTagIds,
    direction,
    selectedStatuses,
    questionCount,
    cards,
    currentIndex,
    submitted,
    isLoading,
    // computed
    scopeCount,
    statusCounts,
    countOptions,
    currentCard,
    allAnswered,
    correctCount,
    frontText,
    backText,
    // methods
    init,
    onClickTag,
    onClickStatus,
    onStartQuiz,
    onFlipCard,
    onAnswer,
    onNext,
    onPrev,
    onComplete,
    onSubmit,
  };
}
