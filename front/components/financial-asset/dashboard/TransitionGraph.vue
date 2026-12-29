<template>
  <div class="h-72">
    <ClientOnly>
      <Line :data="chartData" :options="chartOptions" />
    </ClientOnly>
  </div>
</template>

<script setup lang="ts">
import type { TooltipItem } from "chart.js";
import { Line } from "vue-chartjs";

import type {
  FinancialAssetSnapshot,
  FinancialAssetTransition,
} from "~/generated/api/client";
import {
  accountLabels,
  formatYen,
  getCarriedAccounts,
} from "~/utils/financialAsset";

const VALUATION_COLOR = "#2a78d6";
const COST_COLOR = "#777777";

const props = defineProps<{
  transitions: FinancialAssetTransition[];
  /** 取込履歴。省略すると、保有数量を引き継いだ月の注記を表示しない */
  snapshots?: FinancialAssetSnapshot[];
}>();

const months = computed(() =>
  props.transitions.map((transition) => ({
    ...transition,
    carried: getCarriedAccounts(transition.targetMonth, props.snapshots ?? [])
      .map((account) => accountLabels[account])
      .join(", "),
  })),
);

const chartData = computed(() => {
  const line = (label: string, color: string, data: number[]) => ({
    label,
    data,
    borderColor: color,
    borderWidth: 2,
    backgroundColor: color,
    pointRadius: 4,
    pointHoverRadius: 6,
  });
  return {
    labels: months.value.map((m) => m.targetMonth),
    datasets: [
      line(
        "Valuation",
        VALUATION_COLOR,
        months.value.map((m) => m.valuationAmount),
      ),
      {
        ...line(
          "Cost",
          COST_COLOR,
          months.value.map((m) => m.costAmount),
        ),
        borderDash: [6, 4],
      },
    ],
  };
});

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: { duration: 0 },
  interaction: { mode: "index" as const, intersect: false },
  scales: {
    x: { grid: { display: false } },
    y: {
      beginAtZero: true,
      grid: { color: "#e5e5e5" },
      ticks: {
        maxTicksLimit: 6,
        callback: (value: number | string) => formatYen(Number(value)),
      },
    },
  },
  plugins: {
    legend: {
      display: true,
      align: "end" as const,
      labels: { usePointStyle: true, pointStyle: "line" },
    },
    tooltip: {
      callbacks: {
        label: (item: TooltipItem<"line">) =>
          ` ${item.dataset.label}: ${formatYen(item.parsed.y ?? 0)}`,
        footer: (items: TooltipItem<"line">[]) => {
          const month = months.value[items[0]?.dataIndex ?? -1];
          return month?.carried ? `Carried over: ${month.carried}` : "";
        },
      },
    },
  },
}));
</script>
