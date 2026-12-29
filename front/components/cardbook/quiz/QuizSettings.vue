<template>
  <Panel>
    <h3>
      <Icon name="tabler:settings" class="adjust-icon-4" />
      <span class="font-cursive font-bold ml-2">Quiz Settings</span>
    </h3>
    <div class="flex flex-col gap-4 mt-4 ml-4">
      <!-- Direction -->
      <div
        :class="
          layout === 'vertical'
            ? 'flex flex-col gap-2'
            : 'flex items-center gap-4'
        "
      >
        <span class="font-cursive w-32 shrink-0">Direction</span>
        <div
          :class="layout === 'vertical' ? 'flex flex-col gap-2' : 'flex gap-6'"
        >
          <label
            v-for="d in (['FRONT_TO_BACK', 'BACK_TO_FRONT'] as const)"
            :key="d"
            class="flex items-center gap-2 cursor-pointer"
          >
            <input
              :checked="direction === d"
              type="radio"
              :value="d"
              class="accent-gray-800"
              @change="$emit('update:direction', d)"
            />
            <span>{{ getCardbookDirectionLabel(d) }}</span>
          </label>
        </div>
      </div>

      <!-- Count -->
      <div
        :class="
          layout === 'vertical'
            ? 'flex flex-col gap-2'
            : 'flex items-center gap-4'
        "
      >
        <span class="font-cursive w-32 shrink-0">Count</span>
        <div class="flex items-center gap-2">
          <SelectBox
            :model-value="String(questionCount)"
            :options="
              countOptions.map((n) => ({ label: String(n), value: String(n) }))
            "
            :placeholder="
              countOptions.length === 0 ? 'No cards in scope' : undefined
            "
            select-wrapper-class="w-24"
            @update:model-value="(v: string) => $emit('update:questionCount', Number(v))"
          />
          <span class="text-sm text-gray-500 ml-4"
            >/ {{ scopeCount }} in scope</span
          >
        </div>
      </div>

      <!-- Status -->
      <div
        v-if="statusCounts"
        :class="
          layout === 'vertical'
            ? 'flex flex-col gap-2'
            : 'flex items-center gap-4'
        "
      >
        <span class="font-cursive w-32 shrink-0">Status</span>
        <span class="text-sm text-gray-500"
          >Unanswered {{ statusCounts.unanswered }} / Incorrect
          {{ statusCounts.incorrect }} / Correct
          {{ statusCounts.correct }}</span
        >
      </div>
    </div>
    <div class="flex justify-center mr-4 mt-4">
      <Button
        type="action"
        size="normal"
        button-class="w-40"
        :disabled="countOptions.length === 0 || isLoading"
        @click:button="$emit('start')"
      >
        <Icon name="tabler:player-play" class="text-base translate-y-0.5" />
        <span class="font-bold ml-2">Start Quiz</span>
      </Button>
    </div>
  </Panel>
</template>

<script setup lang="ts">
import Panel from "~/components/common/Panel.vue";
import Button from "~/components/common/Button.vue";
import SelectBox from "~/components/common/SelectBox.vue";
import type { QuizDirection, QuizStatusCounts } from "~/utils/vocabularyQuiz";
import { getCardbookDirectionLabel } from "~/utils/cardbookQuiz";

defineProps<{
  direction: QuizDirection;
  questionCount: number;
  countOptions: number[];
  scopeCount: number;
  statusCounts: QuizStatusCounts | null;
  isLoading: boolean;
  layout?: "horizontal" | "vertical";
}>();

defineEmits<{
  (e: "update:direction", value: QuizDirection): void;
  (e: "update:questionCount", value: number): void;
  (e: "start"): void;
}>();
</script>
