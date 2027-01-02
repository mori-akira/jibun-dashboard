<template>
  <div>
    <Breadcrumb
      :items="[
        { text: 'Vocabulary', iconName: 'tabler:book', link: '/m/vocabulary' },
        { text: 'Quiz', iconName: 'tabler:cards', link: '/m/vocabulary/quiz' },
        { text: 'Quiz History', iconName: 'tabler:history' },
      ]"
    />

    <PanelStack mobile>
      <QuizHistoryPanel
        :is-loading="isLoading"
        panel-wrapper-class="overflow-x-auto"
        table-wrapper-class="min-w-96 flex justify-center mt-4 mx-1"
        :visible-fields="[
          'answeredAtFormatted',
          'tagNames',
          'questionCount',
          'correctCount',
        ]"
        modal-box-class="w-[85vw] max-h-[80vh] overflow-y-auto"
        summary-wrapper-class="flex flex-col items-center w-full"
        summary-label-class="bg-gray-800 text-white w-32 font-cursive"
      />
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import QuizHistoryPanel from "~/components/vocabulary/quiz/QuizHistoryPanel.vue";
import { useCommonStore } from "~/stores/common";
import { useVocabularyStore } from "~/stores/vocabulary";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { getErrorMessage } from "~/utils/error";

definePageMeta({ layout: "mobile" });

const commonStore = useCommonStore();
const vocabularyStore = useVocabularyStore();
const { isLoading, withLoading } = useLoadingQueue();

onMounted(async () => {
  await withLoading(async () => {
    try {
      await Promise.all([
        vocabularyStore.fetchQuizHistories(),
        vocabularyStore.fetchVocabularyTags(),
        vocabularyStore.fetchVocabularies(),
      ]);
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    }
  });
});
</script>
