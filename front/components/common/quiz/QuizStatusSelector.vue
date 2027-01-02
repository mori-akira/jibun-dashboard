<template>
  <div
    :class="
      layout === 'vertical' ? 'flex flex-col gap-2' : 'flex items-center gap-4'
    "
  >
    <span class="font-cursive w-32 shrink-0">Status</span>
    <div :class="layout === 'vertical' ? 'flex flex-col gap-2' : 'flex gap-6'">
      <label
        v-for="s in QUIZ_STATUSES"
        :key="s"
        class="flex items-center gap-2 cursor-pointer"
      >
        <input
          :checked="selectedStatuses.includes(s)"
          type="checkbox"
          :value="s"
          class="accent-gray-800"
          @change="$emit('click:status', s)"
        />
        <span>{{ labels[s] }}</span>
        <span class="text-sm text-gray-500">{{ statusCounts[s] }}</span>
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  QUIZ_STATUSES,
  type QuizStatus,
  type QuizStatusCounts,
} from "~/utils/quizStatus";

defineProps<{
  statusCounts: QuizStatusCounts;
  selectedStatuses: QuizStatus[];
  layout?: "horizontal" | "vertical";
}>();

defineEmits<{
  (e: "click:status", status: QuizStatus): void;
}>();

const labels: Record<QuizStatus, string> = {
  UNANSWERED: "Unanswered",
  INCORRECT: "Incorrect",
  CORRECT: "Correct",
};
</script>
