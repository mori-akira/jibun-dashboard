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
          @click:button="() => navigateTo(`/share/${token}/financial-asset/holdings`)"
        >
          <Icon name="tabler:list" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Holdings</span>
        </Button>
      </div>
    </div>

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

    <PanelStack v-else-if="isLoaded && !current">
      <Panel>
        <p class="p-8 text-center">No holdings yet.</p>
      </Panel>
    </PanelStack>

    <PanelStack v-else-if="current">
      <SummaryPanel
        :valuation="current.valuationAmount"
        :cost="current.costAmount"
        :last-month-valuation="transitions.at(-2)?.valuationAmount"
      />

      <div class="flex gap-4">
        <Panel wrapper-class="w-8/12 min-w-0">
          <h3>
            <Icon name="tabler:graph" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Transition</span>
          </h3>
          <TransitionGraph :transitions="transitions" class="mt-4" />
        </Panel>
        <Panel wrapper-class="w-4/12 min-w-0">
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
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import { AxiosError } from "axios";
import type { Ref } from "vue";
import { useApiClient } from "~/composables/common/useApiClient";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import SummaryPanel from "~/components/financial-asset/SummaryPanel.vue";
import CompositionGraph from "~/components/financial-asset/dashboard/CompositionGraph.vue";
import TransitionGraph from "~/components/financial-asset/dashboard/TransitionGraph.vue";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { useSettingStore } from "~/stores/setting";
import { getComposition } from "~/utils/financialAsset";

definePageMeta({ layout: "share" });

const route = useRoute();
const token = route.params.token as string;
const { getShareApi } = useApiClient();
const financialAssetStore = useFinancialAssetStore();
const settingStore = useSettingStore();

const status = ref<"ok" | "forbidden" | "gone">("ok");
const isLoaded = ref(false);
const shareStatus = inject<Ref<"ok" | "gone">>("shareStatus")!;

onMounted(async () => {
  try {
    const res = await getShareApi().getShareFinancialAssetTransitions(token);
    financialAssetStore.transitions = res.data;
    isLoaded.value = true;
  } catch (err) {
    if (err instanceof AxiosError) {
      if (err.response?.status === 403) status.value = "forbidden";
      else if (err.response?.status === 410) status.value = "gone";
    }
  }
  if (status.value === "gone") shareStatus.value = "gone";
});

const transitions = computed(() => financialAssetStore.transitions ?? []);

// 最後の月は当月で、現時点の値が入っている
const current = computed(() => transitions.value.at(-1));

const composition = computed(() => {
  const colors = settingStore.setting?.financialAsset;
  return current.value && colors && getComposition(current.value, colors);
});
</script>
