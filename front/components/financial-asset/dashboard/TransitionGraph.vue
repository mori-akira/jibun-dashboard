<template>
  <div>
    <div class="h-72">
      <ClientOnly>
        <Line :data="chartData" :options="chartOptions" />
      </ClientOnly>
    </div>
    <p v-if="hasCarried" class="mt-2 text-sm text-gray-600">
      Hollow points include holdings carried over from an earlier month.
    </p>
    <details class="mt-2">
      <summary class="cursor-pointer font-cursive text-sm">Show Table</summary>
      <table class="mt-2 w-full max-w-3xl text-sm">
        <thead>
          <tr class="font-cursive border-b border-[#999]">
            <th class="px-2 text-left">Month</th>
            <th class="px-2 text-right">Valuation</th>
            <th class="px-2 text-right">Cost</th>
            <th class="px-2 text-right">Profit / Loss</th>
            <th class="px-2 text-left">Carried Over</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in months.toReversed()" :key="m.targetMonth">
            <td class="px-2">{{ m.targetMonth }}</td>
            <td class="px-2 text-right">{{ formatYen(m.valuationAmount) }}</td>
            <td class="px-2 text-right">{{ formatYen(m.costAmount) }}</td>
            <td
              :class="[
                'px-2 text-right',
                getProfitClass(m.valuationAmount - m.costAmount),
              ]"
            >
              {{ formatSignedYen(m.valuationAmount - m.costAmount) }}
            </td>
            <td class="px-2">{{ m.carried }}</td>
          </tr>
        </tbody>
      </table>
    </details>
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
  formatSignedYen,
  formatYen,
  getCarriedAccounts,
  getProfitClass,
} from "~/utils/financialAsset";

const VALUATION_COLOR = "#2a78d6";
const COST_COLOR = "#777777";

const props = defineProps<{
  transitions: FinancialAssetTransition[];
  snapshots: FinancialAssetSnapshot[];
}>();

const months = computed(() =>
  props.transitions.map((transition) => ({
    ...transition,
    carried: getCarriedAccounts(transition.targetMonth, props.snapshots)
      .map((account) => accountLabels[account])
      .join(", "),
  })),
);
const hasCarried = computed(() => months.value.some((m) => m.carried));

const chartData = computed(() => {
  // 引き継いだ値を含む月は、点を白抜きにする
  const line = (label: string, color: string, data: number[]) => ({
    label,
    data,
    borderColor: color,
    borderWidth: 2,
    backgroundColor: color,
    pointBackgroundColor: months.value.map((m) =>
      m.carried ? "#ffffff" : color,
    ),
    pointBorderColor: color,
    pointBorderWidth: 2,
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
        // 白抜きの点でも、系列の色を示す
        labelColor: ({ dataset }: TooltipItem<"line">) => ({
          borderColor: String(dataset.borderColor),
          backgroundColor: String(dataset.borderColor),
        }),
        footer: (items: TooltipItem<"line">[]) => {
          const month = months.value[items[0]?.dataIndex ?? -1];
          return month?.carried ? `Carried over: ${month.carried}` : "";
        },
      },
    },
  },
}));
</script>
