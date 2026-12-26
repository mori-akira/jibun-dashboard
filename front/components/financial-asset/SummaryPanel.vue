<template>
  <Panel>
    <h3>
      <Icon name="tabler:coin-yen" class="adjust-icon-4" />
      <span class="font-cursive font-bold ml-2">Summary</span>
    </h3>
    <dl class="flex flex-wrap gap-x-16 gap-y-4 mt-4 px-4">
      <div>
        <dt class="font-cursive text-sm">Valuation</dt>
        <dd class="text-2xl font-bold">{{ formatYen(valuation) }}</dd>
      </div>
      <div v-for="item in changes" :key="item.label">
        <dt class="font-cursive text-sm">{{ item.label }}</dt>
        <dd
          v-if="item.change"
          :class="['text-2xl font-bold', getProfitClass(item.change.amount)]"
        >
          {{ formatSignedYen(item.change.amount) }}
          <span class="text-base"
            >({{ formatRate(item.change.rate, true) }})</span
          >
        </dd>
        <dd v-else class="text-2xl font-bold">-</dd>
      </div>
    </dl>
  </Panel>
</template>

<script setup lang="ts">
import Panel from "~/components/common/Panel.vue";
import {
  formatRate,
  formatSignedYen,
  formatYen,
  getChange,
  getProfitClass,
} from "~/utils/financialAsset";

const props = defineProps<{
  valuation: number;
  cost: number;
  /** 先月末の評価額。比べる対象がなければ undefined */
  lastMonthValuation?: number;
}>();

const changes = computed(() => [
  { label: "Profit / Loss", change: getChange(props.valuation, props.cost) },
  {
    label: "vs. Last Month-End",
    change:
      props.lastMonthValuation === undefined
        ? undefined
        : getChange(props.valuation, props.lastMonthValuation),
  },
]);
</script>
