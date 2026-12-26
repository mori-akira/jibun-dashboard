<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[
          {
            text: 'Financial Asset',
            iconName: 'tabler:chart-pie',
            link: '/financial-asset',
          },
          { text: 'Holdings', iconName: 'tabler:list' },
        ]"
      />
      <div class="flex items-center mr-4">
        <Button
          type="navigation"
          size="small"
          button-class="w-32"
          @click:button="() => navigateTo('/financial-asset/edit')"
        >
          <Icon name="tabler:file-import" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Import</span>
        </Button>
      </div>
    </div>

    <Panel>
      <h3>
        <Icon name="tabler:search" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">Condition</span>
      </h3>
      <MultiOptionSelector
        v-for="selector in selectors"
        :key="selector.key"
        :label="selector.label"
        :options="Object.values(selector.labels)"
        :values="Object.keys(selector.labels)"
        :selected-options="condition[selector.key]"
        wrapper-class="m-4 flex justify-start items-center"
        label-class="w-25 font-cursive"
        @click:value="(value) => onClickOption(selector.key, value)"
      />
    </Panel>

    <Panel wrapper-class="overflow-x-auto">
      <div class="flex justify-between items-start">
        <h3>
          <Icon name="tabler:list" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Holdings</span>
        </h3>
        <div class="flex items-center gap-4">
          <span class="text-sm text-gray-600">
            eMAXIS prices are updated daily at 6:00.
          </span>
          <Button
            type="action"
            size="small"
            :disabled="isUpdatingPrices"
            @click:button="onUpdatePrices"
          >
            <Icon
              name="tabler:refresh"
              :class="[
                'text-base translate-y-0.5',
                { 'animate-spin': isUpdatingPrices },
              ]"
            />
            <span class="font-bold ml-2">{{
              isUpdatingPrices ? "Updating..." : "Update Prices"
            }}</span>
          </Button>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-x-8 gap-y-2 mt-4">
        <span>
          <span class="font-cursive">Valuation</span>
          <span class="font-bold ml-2">{{ formatYen(totals.valuation) }}</span>
        </span>
        <span>
          <span class="font-cursive">Profit / Loss</span>
          <span :class="['font-bold ml-2', getProfitClass(totals.profitLoss)]">
            {{ formatSignedYen(totals.profitLoss) }} ({{
              formatRate(totals.profitRate, true)
            }})
          </span>
        </span>
        <span class="text-sm text-gray-600">
          <span
            v-for="[account, date] in baseDates"
            :key="account"
            class="mr-4"
          >
            {{ accountLabels[account] }}: as of {{ date }}
          </span>
        </span>
      </div>

      <div class="relative mt-4">
        <HoldingsTable
          :securities="securities"
          :select-version="selectVersion"
          @change:asset-type="onChangeAssetType"
        />
        <LoadingOverlay
          :is-loading="isLoading"
          :fullscreen="false"
          bg-class="bg-black/50"
          wrapper-class="rounded-lg"
        />
      </div>
    </Panel>

    <Dialog
      :show-dialog="showInfoDialog"
      type="info"
      :message="infoDialogMessage"
      button-type="ok"
      @click:ok="onInfoOk"
      @close="onInfoOk"
    />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";

import type {
  FinancialAssetPriceTaskStatus,
  FinancialAssetType,
} from "~/generated/api/client";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Dialog from "~/components/common/Dialog.vue";
import LoadingOverlay from "~/components/common/LoadingOverlay.vue";
import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import Panel from "~/components/common/Panel.vue";
import HoldingsTable from "~/components/financial-asset/holdings/HoldingsTable.vue";
import { useInfoDialog } from "~/composables/common/useDialog";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { usePolling } from "~/composables/common/usePolling";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { withErrorHandling } from "~/utils/api-call";
import { getErrorMessage } from "~/utils/error";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
  filterHoldings,
  formatRate,
  formatSignedYen,
  formatYen,
  getProfitClass,
  groupBySecurity,
  sumHoldings,
} from "~/utils/financialAsset";
import type { HoldingCondition, SecurityHolding } from "~/utils/financialAsset";

const { t } = useI18n();
const commonStore = useCommonStore();
const financialAssetStore = useFinancialAssetStore();
const { isLoading, withLoading } = useLoadingQueue();
const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
  useInfoDialog();

const fetchHoldings = async () => {
  await withLoading(async () => {
    try {
      await financialAssetStore.fetchHoldings();
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    }
  });
};
onMounted(fetchHoldings);

// ── Condition ────────────────────────────────────────────────────────────────

const selectors: {
  key: keyof HoldingCondition;
  label: string;
  labels: Record<string, string>;
}[] = [
  { key: "accounts", label: "Account", labels: accountLabels },
  { key: "assetTypes", label: "Type", labels: assetTypeLabels },
  { key: "depositTypes", label: "Deposit", labels: depositTypeLabels },
];
const condition = ref<HoldingCondition>({
  accounts: [],
  assetTypes: [],
  depositTypes: [],
});
const onClickOption = (key: keyof HoldingCondition, value: string) => {
  const selected = condition.value[key];
  condition.value[key] = selected.includes(value)
    ? selected.filter((e) => e !== value)
    : [...selected, value];
};

const filtered = computed(() =>
  filterHoldings(financialAssetStore.holdings ?? [], condition.value),
);
const totals = computed(() => sumHoldings(filtered.value));
const securities = computed(() => groupBySecurity(filtered.value));
const baseDates = computed(
  () => new Map(filtered.value.map((h) => [h.account, h.baseDate])),
);

// ── Asset type ───────────────────────────────────────────────────────────────

const selectVersion = ref(0);
const onChangeAssetType = async (
  { securityId }: SecurityHolding,
  assetType: FinancialAssetType,
) => {
  const result = await withErrorHandling(
    () => financialAssetStore.putSecurity(securityId, assetType),
    commonStore,
  );
  if (result) {
    await fetchHoldings();
  } else {
    selectVersion.value++;
  }
};

// ── Price update ─────────────────────────────────────────────────────────────

const isRequesting = ref(false);
const taskId = ref<string>();
const { isActive: isPolling, start: startPolling } =
  usePolling<FinancialAssetPriceTaskStatus>({
    intervalMs: 2000,
    timeoutMs: 2 * 60 * 1000,
    async onPoll() {
      try {
        return await financialAssetStore.fetchPriceTaskStatus(taskId.value!);
      } catch (err) {
        console.error(err);
        commonStore.addErrorMessage(getErrorMessage(err));
        throw err;
      }
    },
    async shouldStop({ result }) {
      if (result === "FAILED") {
        commonStore.addErrorMessage("Failed to update the prices.");
      } else if (result === "COMPLETED") {
        await fetchHoldings();
        // ダイアログを閉じるまで待つと、更新中の表示が残る
        void openInfoDialog(t("message.info.completeSuccessfully"));
      }
      return result === "COMPLETED" || result === "FAILED";
    },
    onTimeout: () => {
      commonStore.addErrorMessage(t("message.error.timeout"));
    },
  });
const isUpdatingPrices = computed(() => isRequesting.value || isPolling.value);

const onUpdatePrices = async () => {
  isRequesting.value = true;
  try {
    taskId.value = await financialAssetStore.postPriceTask();
    await startPolling();
  } catch (err) {
    console.error(err);
    commonStore.addErrorMessage(getErrorMessage(err));
  } finally {
    isRequesting.value = false;
  }
};
</script>
