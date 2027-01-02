<template>
  <div>
    <PanelStack :mobile="mobile">
      <Panel :wrapper-class="panelClass">
        <h3>
          <Icon name="tabler:target" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Goal</span>
        </h3>
        <WeightGoalSummary
          v-if="weightStore.goal !== undefined"
          :goal="weightStore.goal"
          :latest="weights.at(-1)?.weight"
          :mobile="mobile"
          class="mt-4"
          @click:edit="editTarget = GOAL"
        />
      </Panel>

      <Panel :wrapper-class="panelClass">
        <h3>
          <Icon name="tabler:calendar-month" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Calendar</span>
        </h3>
        <WeightCalendar
          :weights="weights"
          :today="today"
          :mobile="mobile"
          class="mt-4"
          @click:date="(date) => (editTarget = date)"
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
          :goal="weightStore.goal ?? undefined"
          :today="today"
          :mobile="mobile"
          class="mt-4"
        />
      </Panel>
    </PanelStack>

    <ModalWindow
      :show-modal="editTarget !== undefined"
      modal-box-class="w-96 max-w-[90vw]"
      @close="onCloseModal"
    >
      <WeightEditor
        v-if="editTarget"
        :title="editTarget"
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
import PanelStack from "~/components/common/PanelStack.vue";
import WeightCalendar from "~/components/weight/WeightCalendar.vue";
import WeightEditor from "~/components/weight/WeightEditor.vue";
import WeightGoalSummary from "~/components/weight/WeightGoalSummary.vue";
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

const fetchAll = () =>
  withErrorHandling(
    () => Promise.all([weightStore.fetchWeights(), weightStore.fetchGoal()]),
    commonStore,
  );
onMounted(fetchAll);

// 開いたまま日付が変わった後に、通知などから戻ってきたら、今日の日付に合わせる
const onVisibilityChange = async () => {
  if (!document.hidden && today.value !== getTodayJST()) {
    today.value = getTodayJST();
    await fetchAll();
  }
};
onMounted(() =>
  document.addEventListener("visibilitychange", onVisibilityChange),
);
onUnmounted(() =>
  document.removeEventListener("visibilitychange", onVisibilityChange),
);

// モーダルで編集する対象。対象年月日か、目標（GOAL）
const GOAL = "Goal";
const editTarget = ref<string>();
const editWeight = computed(() =>
  editTarget.value === GOAL
    ? (weightStore.goal ?? undefined)
    : weights.value.find((w) => w.targetDate === editTarget.value)?.weight,
);

const closeModal = () => {
  editTarget.value = undefined;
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

/** 更新に成功したらモーダルを閉じ、表示を取得し直す。 */
const update = async (caller: () => Promise<void>) => {
  if (await withErrorHandling(caller, commonStore)) {
    closeModal();
    await fetchAll();
  }
};

const onSubmit = async (weight: number) => {
  const target = editTarget.value;
  if (target) {
    await update(() =>
      target === GOAL
        ? weightStore.putGoal(weight)
        : weightStore.putWeight(target, weight),
    );
  }
};

const onDelete = async () => {
  const target = editTarget.value;
  if (!target) return;
  const name = target === GOAL ? "goal" : "record";
  if (await openConfirmDialog(`Confirm deletion of this ${name}?`)) {
    await update(() =>
      target === GOAL
        ? weightStore.deleteGoal()
        : weightStore.deleteWeight(target),
    );
  }
};
</script>
