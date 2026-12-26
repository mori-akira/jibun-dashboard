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
      <TextBox
        v-model="condition.keyword"
        label="Keyword"
        wrapper-class="m-4 items-center"
        label-class="w-25 font-cursive"
        input-wrapper-class="w-[28rem]"
      />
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

    <Panel>
      <h3>
        <Icon name="tabler:coin-yen" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">Summary</span>
      </h3>
      <dl class="flex flex-wrap gap-x-16 gap-y-4 mt-4 px-4">
        <div>
          <dt class="font-cursive text-sm">Valuation</dt>
          <dd class="text-4xl font-bold">{{ formatYen(totals.valuation) }}</dd>
        </div>
        <div>
          <dt class="font-cursive text-sm">Profit / Loss</dt>
          <dd
            :class="['text-2xl font-bold', getProfitClass(totals.profitLoss)]"
          >
            {{ formatSignedYen(totals.profitLoss) }}
            <span class="text-base"
              >({{ formatRate(totals.profitRate, true) }})</span
            >
          </dd>
        </div>
        <div>
          <dt class="font-cursive text-sm">vs. Last Month-End</dt>
          <dd
            v-if="monthlyChange"
            :class="[
              'text-2xl font-bold',
              getProfitClass(monthlyChange.amount),
            ]"
          >
            {{ formatSignedYen(monthlyChange.amount) }}
            <span class="text-base"
              >({{ formatRate(monthlyChange.rate, true) }})</span
            >
          </dd>
          <dd v-else class="text-2xl font-bold">-</dd>
        </div>
      </dl>
    </Panel>

    <Panel wrapper-class="overflow-x-auto">
      <div class="flex justify-between items-start">
        <h3>
          <Icon name="tabler:list" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Holdings</span>
        </h3>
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

      <div class="relative mt-4">
        <HoldingsTable
          :securities="securities"
          @click:row="(securityId) => (selectedId = securityId)"
        />
        <LoadingOverlay
          :is-loading="isLoading"
          :fullscreen="false"
          bg-class="bg-black/50"
          wrapper-class="rounded-lg"
        />
      </div>
    </Panel>

    <Panel>
      <h3>
        <Icon name="tabler:history" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">Last Import</span>
      </h3>
      <dl class="flex flex-wrap gap-x-16 gap-y-4 mt-4 px-4">
        <div
          v-for="(label, account) in accountLabels"
          :key="account"
          class="flex items-baseline gap-4"
        >
          <dt>{{ label }}</dt>
          <dd class="font-bold">
            {{ formatToJST(lastImportedAt.get(account)) ?? "-" }}
          </dd>
        </div>
      </dl>
    </Panel>

    <ModalWindow :show-modal="!!selected" @close="selectedId = undefined">
      <HoldingDetail v-if="selected" :security="selected" />
    </ModalWindow>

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

import type { FinancialAssetPriceTaskStatus } from "~/generated/api/client";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Dialog from "~/components/common/Dialog.vue";
import LoadingOverlay from "~/components/common/LoadingOverlay.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import Panel from "~/components/common/Panel.vue";
import TextBox from "~/components/common/TextBox.vue";
import HoldingDetail from "~/components/financial-asset/holdings/HoldingDetail.vue";
import HoldingsTable from "~/components/financial-asset/holdings/HoldingsTable.vue";
import { useInfoDialog } from "~/composables/common/useDialog";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { usePolling } from "~/composables/common/usePolling";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { formatToJST } from "~/utils/date";
import { getErrorMessage } from "~/utils/error";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
  filterHoldings,
  formatRate,
  formatSignedYen,
  formatYen,
  getChange,
  getLastImportedAt,
  getProfitClass,
  groupBySecurity,
  sumHoldings,
} from "~/utils/financialAsset";
import type { HoldingCondition } from "~/utils/financialAsset";

const { t } = useI18n();
const commonStore = useCommonStore();
const financialAssetStore = useFinancialAssetStore();
const { isLoading, withLoading } = useLoadingQueue();
const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
  useInfoDialog();

const fetchWithLoading = async (fetch: () => Promise<void>) => {
  await withLoading(async () => {
    try {
      await fetch();
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    }
  });
};
const fetchHoldings = () =>
  Promise.all([
    fetchWithLoading(financialAssetStore.fetchHoldings),
    fetchWithLoading(financialAssetStore.fetchLastMonthHoldings),
  ]);
onMounted(async () => {
  await Promise.all([
    fetchHoldings(),
    fetchWithLoading(financialAssetStore.fetchSnapshots),
  ]);
});

// ── Condition ────────────────────────────────────────────────────────────────

type SelectorKey = Exclude<keyof HoldingCondition, "keyword">;
const selectors: {
  key: SelectorKey;
  label: string;
  labels: Record<string, string>;
}[] = [
  { key: "accounts", label: "Account", labels: accountLabels },
  { key: "assetTypes", label: "Type", labels: assetTypeLabels },
  { key: "depositTypes", label: "Deposit", labels: depositTypeLabels },
];
const condition = ref<HoldingCondition>({
  keyword: "",
  accounts: [],
  assetTypes: [],
  depositTypes: [],
});
const onClickOption = (key: SelectorKey, value: string) => {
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
const monthlyChange = computed(() => {
  const lastMonth = financialAssetStore.lastMonthHoldings;
  // 先月末までに取込がなければ、比べる対象がない
  if (!lastMonth?.length) {
    return undefined;
  }
  return getChange(
    totals.value.valuation,
    sumHoldings(filterHoldings(lastMonth, condition.value)).valuation,
  );
});

// ── Last import ──────────────────────────────────────────────────────────────

const lastImportedAt = computed(() =>
  getLastImportedAt(financialAssetStore.snapshots ?? []),
);

// ── Detail ───────────────────────────────────────────────────────────────────

const selectedId = ref<string>();
const selected = computed(() =>
  securities.value.find((s) => s.securityId === selectedId.value),
);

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
