<template>
  <Panel>
    <h3>
      <Icon name="tabler:coin-yen" class="adjust-icon-4" />
      <span class="font-cursive font-bold ml-2">Summary</span>
    </h3>
    <SummaryFigures v-bind="props" class="mt-4 px-4" />
  </Panel>
</template>

<script setup lang="ts">
import Panel from "~/components/common/Panel.vue";
import SummaryFigures from "~/components/financial-asset/SummaryFigures.vue";

const props = defineProps<{
  valuation: number;
  cost: number;
  /** 先月末の評価額。比べる対象がなければ undefined */
  lastMonthValuation?: number;
}>();
</script>
