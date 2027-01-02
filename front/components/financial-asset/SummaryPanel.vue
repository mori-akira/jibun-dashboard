<template>
  <Panel title="Summary" icon="tabler:coin-yen">
    <SummaryFigures
      :valuation="valuation"
      :cost="cost"
      :last-month-valuation="lastMonthValuation"
      :class="['mt-4', stacked ? 'flex-col w-fit mx-auto' : 'px-4']"
    />
  </Panel>
</template>

<script setup lang="ts">
import Panel from "~/components/common/Panel.vue";
import SummaryFigures from "~/components/financial-asset/SummaryFigures.vue";

defineProps<{
  valuation: number;
  cost: number;
  /** 先月末の評価額。比べる対象がなければ undefined */
  lastMonthValuation?: number;
  /** 幅の狭い画面用に、縦に並べて中央に置く */
  stacked?: boolean;
}>();
</script>
