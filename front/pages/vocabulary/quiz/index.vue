<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[
          { text: 'Vocabulary', iconName: 'tabler:book', link: '/vocabulary' },
          { text: 'Quiz', iconName: 'tabler:cards' },
        ]"
      />
      <div class="flex items-center mr-4">
        <Button
          v-if="phase === 'settings'"
          type="navigation"
          size="small"
          html-type="button"
          button-class="w-38"
          @click:button="() => navigateTo('/vocabulary/quiz/history')"
        >
          <Icon name="tabler:history" class="text-base translate-y-0.5" />
          <span class="ml-2">Quiz History</span>
        </Button>
      </div>
    </div>

    <PanelStack>
      <!-- Settings Phase -->
      <template v-if="phase === 'settings'">
        <QuizSettings
          :vocabulary-tags="vocabularyStore.vocabularyTags ?? []"
          :selected-tag-ids="selectedTagIds"
          :direction="direction"
          :question-count="questionCount"
          :count-options="countOptions"
          :scope-count="scopeCount"
          :status-counts="statusCounts"
          :selected-statuses="selectedStatuses"
          :is-loading="isLoading"
          @click:tag="onClickTag"
          @click:status="onClickStatus"
          @update:direction="direction = $event"
          @update:question-count="questionCount = $event"
          @start="onStartQuiz"
        />
      </template>

      <!-- Quiz Phase -->
      <template v-else-if="phase === 'quiz'">
        <QuizCard
          :current-index="currentIndex"
          :total-count="cards.length"
          :flipped="currentCard.flipped"
          :result="currentCard.result"
          :all-answered="allAnswered"
          :direction="direction"
          term-label="Name"
          :front-text="frontText"
          :back-text="backText"
          flashcard-class="w-160"
          @flip="onFlipCard"
          @answer="onAnswer"
          @prev="onPrev"
          @next="onNext"
          @complete="onComplete"
        />
      </template>

      <!-- Complete Phase -->
      <template v-else-if="phase === 'complete'">
        <QuizResult
          :correct-count="correctCount"
          :total-count="cards.length"
          :submitted="submitted"
          :is-loading="isLoading"
          @submit="onSubmit"
        />
      </template>
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import Button from "~/components/common/Button.vue";
import QuizSettings from "~/components/vocabulary/quiz/QuizSettings.vue";
import QuizCard from "~/components/common/quiz/QuizCard.vue";
import QuizResult from "~/components/common/quiz/QuizResult.vue";
import { useVocabularyStore } from "~/stores/vocabulary";
import { useVocabularyQuiz } from "~/composables/vocabulary/useVocabularyQuiz";

const vocabularyStore = useVocabularyStore();
const {
  phase,
  selectedTagIds,
  direction,
  questionCount,
  cards,
  currentIndex,
  submitted,
  isLoading,
  scopeCount,
  statusCounts,
  selectedStatuses,
  countOptions,
  currentCard,
  allAnswered,
  correctCount,
  frontText,
  backText,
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
} = useVocabularyQuiz();

onMounted(init);
</script>
