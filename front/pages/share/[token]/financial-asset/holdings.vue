<template>
  <div>
    <Breadcrumb
      :items="[
        {
          text: 'Financial Asset',
          iconName: 'tabler:chart-pie',
          link: `/share/${token}/financial-asset`,
        },
        { text: 'Holdings', iconName: 'tabler:list' },
      ]"
    />

    <div
      v-if="status === 'forbidden'"
      class="flex flex-col items-center py-16 gap-2 text-gray-500"
    >
      <Icon name="tabler:lock" class="text-5xl" />
      <p>This share link does not include financial asset data.</p>
    </div>

    <div
      v-else-if="status === 'gone'"
      class="flex flex-col items-center py-16 gap-2 text-gray-500"
    >
      <Icon name="tabler:clock-off" class="text-5xl" />
      <p>This share link has expired.</p>
    </div>

    <template v-else>
      <PanelStack>
        <ConditionPanel
          v-model:keyword="condition.keyword"
          :condition="condition"
          :selectors="selectors"
          @click:option="onClickOption"
        />

        <SummaryPanel
          :valuation="totals.valuation"
          :cost="totals.cost"
          :last-month-valuation="lastMonthValuation"
        />

        <Panel wrapper-class="overflow-x-auto">
          <h3>
            <Icon name="tabler:list" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Holdings</span>
          </h3>
          <div class="mt-4">
            <HoldingsTable
              :securities="securities"
              :is-loading="isLoading"
              @click:row="(securityId) => (selectedId = securityId)"
            />
          </div>
        </Panel>
      </PanelStack>

      <ModalWindow :show-modal="!!selected" @close="selectedId = undefined">
        <HoldingDetail v-if="selected" :security="selected" />
      </ModalWindow>
    </template>
  </div>
</template>

<script setup lang="ts">
import { AxiosError } from "axios";
import type { Ref } from "vue";
import { useApiClient } from "~/composables/common/useApiClient";
import { useHoldingSummary } from "~/composables/financial-asset/useHoldingSummary";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import SummaryPanel from "~/components/financial-asset/SummaryPanel.vue";
import ConditionPanel from "~/components/financial-asset/holdings/ConditionPanel.vue";
import HoldingDetail from "~/components/financial-asset/holdings/HoldingDetail.vue";
import HoldingsTable from "~/components/financial-asset/holdings/HoldingsTable.vue";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { getLastMonthEnd, getTodayJST } from "~/utils/date";

definePageMeta({ layout: "share" });

const route = useRoute();
const token = route.params.token as string;
const { getShareApi } = useApiClient();
const financialAssetStore = useFinancialAssetStore();
const {
  selectors,
  condition,
  onClickOption,
  totals,
  securities,
  lastMonthValuation,
  selectedId,
  selected,
} = useHoldingSummary();

const status = ref<"ok" | "forbidden" | "gone">("ok");
const isLoading = ref(true);
const shareStatus = inject<Ref<"ok" | "gone">>("shareStatus")!;

onMounted(async () => {
  try {
    const [current, lastMonth] = await Promise.all([
      getShareApi().getShareFinancialAssetHoldings(token),
      getShareApi().getShareFinancialAssetHoldings(
        token,
        getLastMonthEnd(getTodayJST()),
      ),
    ]);
    financialAssetStore.holdings = current.data;
    financialAssetStore.lastMonthHoldings = lastMonth.data;
  } catch (err) {
    if (err instanceof AxiosError) {
      if (err.response?.status === 403) status.value = "forbidden";
      else if (err.response?.status === 410) status.value = "gone";
    }
  }
  isLoading.value = false;
  if (status.value === "gone") shareStatus.value = "gone";
});
</script>
