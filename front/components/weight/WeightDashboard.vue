<template>
  <div>
    <Panel :wrapper-class="panelClass">
      <h3>
        <Icon name="tabler:calendar-month" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">Calendar</span>
      </h3>
      <WeightCalendar
        :weights="weights"
        :today="today"
        class="mt-4"
        @click:date="(date) => (editDate = date)"
      />
    </Panel>

    <Panel :wrapper-class="panelClass">
      <h3>
        <Icon name="tabler:graph" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">Transition</span>
      </h3>
      <WeightGraph
        v-if="weightStore.weights"
        :weights="weights"
        :today="today"
        :mobile="mobile"
        class="mt-4"
      />
    </Panel>

    <ModalWindow
      :show-modal="editDate !== undefined"
      modal-box-class="w-96 max-w-[90vw]"
      @close="onCloseModal"
    >
      <WeightEditor
        v-if="editDate"
        :target-date="editDate"
        :weight="editWeight"
        @submit="onSubmit"
        @delete="onDelete"
        @close-modal="onCloseModal"
      />
    </ModalWindow>

    <Dialog
      :show-dialog="showConfirmDialog"
      type="confirm"
      :message="confirmDialogMessage"
      button-type="yesNo"
      @click:yes="onConfirmYes"
      @click:no="onConfirmNo"
      @close="onConfirmNo"
    />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";

import Dialog from "~/components/common/Dialog.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import Panel from "~/components/common/Panel.vue";
import WeightCalendar from "~/components/weight/WeightCalendar.vue";
import WeightEditor from "~/components/weight/WeightEditor.vue";
import WeightGraph from "~/components/weight/WeightGraph.vue";
import { useConfirmDialog } from "~/composables/common/useDialog";
import { useCommonStore } from "~/stores/common";
import { useWeightStore } from "~/stores/weight";
import { withErrorHandling } from "~/utils/api-call";
import { getTodayJST } from "~/utils/date";

defineProps<{
  panelClass?: string;
  mobile?: boolean;
}>();

const { t } = useI18n();
const commonStore = useCommonStore();
const weightStore = useWeightStore();
const {
  showConfirmDialog,
  confirmDialogMessage,
  openConfirmDialog,
  onConfirmYes,
  onConfirmNo,
} = useConfirmDialog();

const today = ref(getTodayJST());
const weights = computed(() => weightStore.weights ?? []);

onMounted(() => withErrorHandling(weightStore.fetchWeights, commonStore));

// 開いたまま日付が変わった後に、通知などから戻ってきたら、今日の日付に合わせる
const onVisibilityChange = async () => {
  if (!document.hidden && today.value !== getTodayJST()) {
    today.value = getTodayJST();
    await withErrorHandling(weightStore.fetchWeights, commonStore);
  }
};
onMounted(() =>
  document.addEventListener("visibilitychange", onVisibilityChange),
);
onUnmounted(() =>
  document.removeEventListener("visibilitychange", onVisibilityChange),
);

const editDate = ref<string>();
const editWeight = computed(
  () => weights.value.find((w) => w.targetDate === editDate.value)?.weight,
);

const closeModal = () => {
  editDate.value = undefined;
  commonStore.setHasUnsavedChange(false);
};

const onCloseModal = async () => {
  if (
    commonStore.hasUnsavedChange &&
    !(await openConfirmDialog(t("message.confirm.checkUnsavedChanges")))
  ) {
    return;
  }
  closeModal();
};

/** 更新に成功したらモーダルを閉じ、一覧を取得し直す。 */
const update = async (caller: () => Promise<void>) => {
  if (await withErrorHandling(caller, commonStore)) {
    closeModal();
    await withErrorHandling(weightStore.fetchWeights, commonStore);
  }
};

const onSubmit = async (weight: number) => {
  const date = editDate.value;
  if (date) {
    await update(() => weightStore.putWeight(date, weight));
  }
};

const onDelete = async () => {
  const date = editDate.value;
  if (date && (await openConfirmDialog("Confirm deletion of this record?"))) {
    await update(() => weightStore.deleteWeight(date));
  }
};
</script>
