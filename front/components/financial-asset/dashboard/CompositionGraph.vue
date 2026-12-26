<template>
  <div class="flex flex-col">
    <!-- canvas の実寸がパネルの最小幅を押し広げないよう overflow で切る -->
    <div class="w-full overflow-hidden">
      <Doughnut
        :labels="items.map((item) => item.label)"
        :values="items.map((item) => item.valuation)"
        :colors="items.map((item) => item.color)"
        :value-format="formatYen"
        center-label="Total"
        :center-value="formatYen(total)"
        wrapper-class="w-full h-60"
      />
    </div>
    <ul class="flex flex-wrap justify-center gap-x-4 gap-y-1 mt-4 text-sm">
      <li v-for="item in items" :key="item.key" class="whitespace-nowrap">
        <span
          class="inline-block w-3 h-3 rounded-[2px] mr-1"
          :style="{ backgroundColor: item.color }"
        ></span>
        {{ item.label }}
        <span class="font-bold ml-1">{{ formatRate(item.share) }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import Doughnut from "~/components/common/graph/Doughnut.vue";
import { formatRate, formatYen } from "~/utils/financialAsset";
import type { CompositionItem } from "~/utils/financialAsset";

const props = defineProps<{ items: CompositionItem[] }>();

const total = computed(() =>
  props.items.reduce((sum, item) => sum + item.valuation, 0),
);
</script>
