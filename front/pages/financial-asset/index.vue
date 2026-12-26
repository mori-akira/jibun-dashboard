<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[{ text: 'Financial Asset', iconName: 'tabler:chart-pie' }]"
      />
      <div class="flex items-center mr-4">
        <Button
          type="navigation"
          size="small"
          button-class="w-32"
          @click:button="() => navigateTo('/financial-asset/holdings')"
        >
          <Icon name="tabler:list" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Holdings</span>
        </Button>
        <Button
          type="navigation"
          size="small"
          button-class="w-32"
          wrapper-class="ml-2"
          @click:button="() => navigateTo('/financial-asset/edit')"
        >
          <Icon name="tabler:file-import" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Import</span>
        </Button>
      </div>
    </div>

    <Panel v-if="isLoaded && !current">
      <p class="p-8 text-center">
        No holdings yet.
        <AnchorLink
          link="/financial-asset/edit"
          text="Import a CSV"
          target="_self"
        />
      </p>
    </Panel>

    <template v-if="current">
      <SummaryPanel
        :valuation="current.valuationAmount"
        :cost="current.costAmount"
        :last-month-valuation="transitions.at(-2)?.valuationAmount"
      />

      <div class="flex">
        <Panel wrapper-class="w-7/12 min-w-0">
          <h3>
            <Icon name="tabler:graph" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Transition</span>
          </h3>
          <TransitionGraph
            :transitions="transitions"
            :snapshots="snapshots"
            class="mt-4"
          />
        </Panel>
        <Panel wrapper-class="w-5/12 min-w-0">
          <h3>
            <Icon name="tabler:chart-bar" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Composition</span>
          </h3>
          <Tabs
            :tabs="compositionTabs"
            button-class="font-cursive whitespace-nowrap"
          >
            <template
              v-for="tab in compositionTabs"
              :key="tab.slot"
              #[tab.slot]
            >
              <CompositionBar
                :items="getComposition(current, tab.slot)"
                class="mt-6"
              />
            </template>
          </Tabs>
        </Panel>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import AnchorLink from "~/components/common/AnchorLink.vue";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Panel from "~/components/common/Panel.vue";
import Tabs from "~/components/common/Tabs.vue";
import SummaryPanel from "~/components/financial-asset/SummaryPanel.vue";
import CompositionBar from "~/components/financial-asset/dashboard/CompositionBar.vue";
import TransitionGraph from "~/components/financial-asset/dashboard/TransitionGraph.vue";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { withErrorHandling } from "~/utils/api-call";
import { getComposition } from "~/utils/financialAsset";
import type { CompositionKey } from "~/utils/financialAsset";

const commonStore = useCommonStore();
const financialAssetStore = useFinancialAssetStore();

const isLoaded = ref(false);
onMounted(async () => {
  isLoaded.value = await withErrorHandling(
    () =>
      Promise.all([
        financialAssetStore.fetchTransitions(),
        financialAssetStore.fetchSnapshots(),
      ]),
    commonStore,
  );
});

const transitions = computed(() => financialAssetStore.transitions ?? []);
const snapshots = computed(() => financialAssetStore.snapshots ?? []);

// 最後の月は当月で、現時点の値が入っている
const current = computed(() => transitions.value.at(-1));

const compositionTabs: { label: string; slot: CompositionKey }[] = [
  { label: "Type", slot: "assetType" },
  { label: "Account", slot: "account" },
  { label: "Deposit", slot: "depositType" },
];
</script>
