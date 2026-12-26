<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[{ text: 'Financial Asset', iconName: 'tabler:chart-pie' }]"
      />
      <Button
        type="navigation"
        size="small"
        html-type="button"
        button-class="w-32"
        @click:button="() => navigateTo('/m/financial-asset/holdings')"
      >
        <Icon name="tabler:list" class="text-base translate-y-0.5" />
        <span class="font-cursive ml-2">Holdings</span>
      </Button>
    </div>

    <div v-if="isLoaded && !current" class="flex-1 w-full mt-4">
      <Panel wrapper-class="w-full ml-2">
        <p class="p-8 text-center">No holdings yet.</p>
      </Panel>
    </div>

    <template v-if="current">
      <div class="flex-1 w-full mt-4">
        <SummaryPanel
          :valuation="current.valuationAmount"
          :cost="current.costAmount"
          :last-month-valuation="transitions.at(-2)?.valuationAmount"
          stacked
          class="w-full ml-2"
        />
      </div>

      <div class="flex-1 w-full mt-4">
        <Panel wrapper-class="w-full ml-2">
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
      </div>

      <div class="flex-1 w-full mt-4">
        <Panel wrapper-class="w-full ml-2">
          <h3>
            <Icon name="tabler:chart-donut" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Composition</span>
          </h3>
          <CompositionGraph
            v-if="composition"
            :items="composition"
            class="mt-4"
          />
        </Panel>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Panel from "~/components/common/Panel.vue";
import SummaryPanel from "~/components/financial-asset/SummaryPanel.vue";
import CompositionGraph from "~/components/financial-asset/dashboard/CompositionGraph.vue";
import TransitionGraph from "~/components/financial-asset/dashboard/TransitionGraph.vue";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { useSettingStore } from "~/stores/setting";
import { withErrorHandling } from "~/utils/api-call";
import { getComposition } from "~/utils/financialAsset";

definePageMeta({
  layout: "mobile",
});

const commonStore = useCommonStore();
const financialAssetStore = useFinancialAssetStore();
const settingStore = useSettingStore();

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

const composition = computed(() => {
  const colors = settingStore.setting?.financialAsset;
  return current.value && colors && getComposition(current.value, colors);
});
</script>
