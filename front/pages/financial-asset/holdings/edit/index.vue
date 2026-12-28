<template>
  <div>
    <!-- 右上にボタンのある他の画面と、パネルの位置を揃える -->
    <div class="min-h-[34px]">
      <Breadcrumb
        :items="[
          {
            text: 'Financial Asset',
            iconName: 'tabler:chart-pie',
            link: '/financial-asset',
          },
          {
            text: 'Holdings',
            iconName: 'tabler:list',
            link: '/financial-asset/holdings',
          },
          { text: 'Edit', iconName: 'tabler:database-edit' },
        ]"
      />
    </div>

    <ConditionPanel
      v-model:keyword="condition.keyword"
      :condition="condition"
      :selectors="selectors"
      @click:option="onClickOption"
    />

    <Panel wrapper-class="overflow-x-auto">
      <h3>
        <Icon name="tabler:list" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">Holdings</span>
      </h3>
      <div class="relative mt-4">
        <HoldingsTable
          :securities="securities"
          editable
          @click:edit="onClickEdit"
        />
        <LoadingOverlay
          :is-loading="isLoading"
          :fullscreen="false"
          bg-class="bg-black/50"
          wrapper-class="rounded-lg"
        />
      </div>
    </Panel>

    <ModalWindow
      :show-modal="!!editTarget"
      modal-box-class="w-1/2 min-w-[40rem] max-h-[80vh] overflow-y-auto"
      @close="onCloseEditModal"
    >
      <FormEditor
        v-if="editTarget"
        :security="editTarget"
        @submit="onSubmitEdit"
        @close-modal="onCloseEditModal"
      />
    </ModalWindow>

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
import { useI18n } from "vue-i18n";

import type { FinancialAssetHoldingBase } from "~/generated/api/client";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Dialog from "~/components/common/Dialog.vue";
import LoadingOverlay from "~/components/common/LoadingOverlay.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import Panel from "~/components/common/Panel.vue";
import ConditionPanel from "~/components/financial-asset/holdings/ConditionPanel.vue";
import HoldingsTable from "~/components/financial-asset/holdings/HoldingsTable.vue";
import FormEditor from "~/components/financial-asset/holdings/edit/FormEditor.vue";
import {
  useConfirmDialog,
  useInfoDialog,
} from "~/composables/common/useDialog";
import { useHoldingSearch } from "~/composables/financial-asset/useHoldingSearch";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { withErrorHandling } from "~/utils/api-call";
import { groupBySecurity } from "~/utils/financialAsset";
import type { SecurityHolding } from "~/utils/financialAsset";

const { t } = useI18n();
const commonStore = useCommonStore();
const financialAssetStore = useFinancialAssetStore();
const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
  useInfoDialog();
const {
  showConfirmDialog,
  confirmDialogMessage,
  openConfirmDialog,
  onConfirmYes,
  onConfirmNo,
} = useConfirmDialog();
const {
  isLoading,
  fetchWithLoading,
  selectors,
  condition,
  onClickOption,
  securities,
} = useHoldingSearch();

const fetchHoldings = () => fetchWithLoading(financialAssetStore.fetchHoldings);
onMounted(fetchHoldings);

const editTarget = ref<SecurityHolding>();
const onClickEdit = (securityId: string) => {
  // 更新では銘柄の全明細を置き換えるので、条件で絞り込む前の保有から探す
  editTarget.value = groupBySecurity(financialAssetStore.holdings ?? []).find(
    (s) => s.securityId === securityId,
  );
};
const onSubmitEdit = async (value: FinancialAssetHoldingBase) => {
  const securityId = editTarget.value?.securityId;
  if (!securityId) {
    return;
  }
  const result = await withErrorHandling(
    () => financialAssetStore.putHolding(securityId, value),
    commonStore,
  );
  if (result) {
    commonStore.setHasUnsavedChange(false);
    editTarget.value = undefined;
    await openInfoDialog(t("message.info.completeSuccessfully"));
    await fetchHoldings();
  }
};
const onCloseEditModal = async () => {
  if (commonStore.hasUnsavedChange) {
    const confirmed = await openConfirmDialog(
      t("message.confirm.checkUnsavedChanges"),
    );
    if (!confirmed) {
      return;
    }
  }
  editTarget.value = undefined;
  commonStore.setHasUnsavedChange(false);
};
</script>
