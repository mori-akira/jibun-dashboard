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
        <span class="ml-2">Holdings</span>
      </Button>
    </div>

    <PanelStack mobile>
      <Panel v-if="isLoaded && !current">
        <p class="p-8 text-center">No holdings yet.</p>
      </Panel>

      <template v-if="current">
        <SummaryPanel
          :valuation="current.valuationAmount"
          :cost="current.costAmount"
          :last-month-valuation="transitions.at(-2)?.valuationAmount"
          stacked
        />

        <Panel title="Transition" icon="tabler:graph">
          <TransitionGraph
            :transitions="transitions"
            :snapshots="snapshots"
            class="mt-4"
          />
        </Panel>

        <Panel title="Composition" icon="tabler:chart-donut">
          <CompositionGraph
            v-if="composition"
            :items="composition"
            class="mt-4"
          />
        </Panel>
      </template>
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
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
