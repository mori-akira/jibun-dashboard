<template>
  <div>
    <Breadcrumb :items="[{ text: 'Setting', iconName: 'tabler:settings' }]" />

    <Form v-slot="{ meta, handleSubmit }">
      <PanelStack mobile>
        <Panel wrapper-class="!p-3">
          <Accordion
            title="General"
            title-class="font-cursive"
            wrapper-class="my-4"
            init-opened
          >
            <PushNotificationSetting />
          </Accordion>

          <Accordion
            title="Weight"
            title-class="font-cursive"
            wrapper-class="my-4"
            init-opened
          >
            <WeightReminderTimesField />
          </Accordion>

          <Button
            :disabled="!meta.valid || !settingStore.setting"
            type="action"
            wrapper-class="flex justify-center my-4"
            @click:button="handleSubmit(onSubmit)"
          >
            <Icon name="tabler:database-share" class="adjust-icon-4" />
            <span class="ml-2">Execute</span>
          </Button>
        </Panel>
      </PanelStack>
    </Form>

    <Dialog
      :show-dialog="showInfoDialog"
      type="info"
      :message="infoDialogMessage"
      button-type="ok"
      @click:ok="onInfoOk"
      @close="onInfoOk"
    />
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
import type { GenericObject, SubmissionHandler } from "vee-validate";
import { Form } from "vee-validate";
import { useI18n } from "vue-i18n";

import Accordion from "~/components/common/Accordion.vue";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Dialog from "~/components/common/Dialog.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import PushNotificationSetting from "~/components/setting/PushNotificationSetting.vue";
import WeightReminderTimesField from "~/components/setting/WeightReminderTimesField.vue";
import { useConfirmDialog, useInfoDialog } from "~/composables/common/useDialog";
import { useCommonStore } from "~/stores/common";
import { useSettingStore } from "~/stores/setting";
import { withErrorHandling } from "~/utils/api-call";

definePageMeta({
  layout: "mobile",
});

const { t } = useI18n();
const commonStore = useCommonStore();
const settingStore = useSettingStore();
const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
  useInfoDialog();
const {
  showConfirmDialog,
  confirmDialogMessage,
  openConfirmDialog,
  onConfirmYes,
  onConfirmNo,
} = useConfirmDialog();

// 別の端末で変更された設定を表示する
onMounted(() => withErrorHandling(settingStore.fetchSetting, commonStore));

onBeforeRouteLeave(async () => {
  if (
    commonStore.hasUnsavedChange &&
    !(await openConfirmDialog(t("message.confirm.checkUnsavedChanges")))
  ) {
    return false;
  }
  commonStore.setHasUnsavedChange(false);
});

const onSubmit: SubmissionHandler<GenericObject> = async (values) => {
  const result = await withErrorHandling(
    () =>
      settingStore.patchSetting({
        weight: { reminderTimes: values.weight.reminderTimes },
      }),
    commonStore,
  );
  if (result) {
    commonStore.setHasUnsavedChange(false);
    await openInfoDialog(t("message.info.completeSuccessfully"));
    navigateTo("/m");
  }
};
</script>
