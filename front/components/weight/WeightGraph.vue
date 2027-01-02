<template>
  <div>
    <MultiOptionSelector
      :options="periods"
      :values="periods"
      :selected-options="[period]"
      wrapper-class="flex justify-end gap-2"
      option-class=""
      @click:value="(value) => (period = value as WeightPeriod)"
    />
    <p v-if="series.dates.length === 0" class="p-8 text-center">
      No records in this period.
    </p>
    <div v-else class="h-72 mt-4">
      <ClientOnly>
        <Line
          :data="chartData"
          :options="chartOptions"
          :plugins="[goalLinePlugin]"
        />
      </ClientOnly>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Chart, Plugin, Tick, TooltipItem } from "chart.js";
import { Line } from "vue-chartjs";

import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import type { Weight } from "~/generated/api/client/api";
import { formatWeight, getWeightSeries, weightPeriods } from "~/utils/weight";
import type { WeightPeriod } from "~/utils/weight";

const LINE_COLOR = "#2a78d6";
const GOAL_COLOR = "#dc2626";

const props = defineProps<{
  weights: Weight[];
  /** 目標体重。未設定なら線を引かない */
  goal?: number;
  /** 今日の日付（yyyy-MM-dd）。グラフの右端になる */
  today: string;
  /** 幅が狭い画面向けに、期間の選択肢と点を減らし、横軸の年を省く */
  mobile?: boolean;
}>();

const periods: WeightPeriod[] = props.mobile ? ["1M", "All"] : [...weightPeriods];
const period = ref<WeightPeriod>(props.mobile ? "1M" : "3M");
const series = computed(() =>
  getWeightSeries(props.weights, period.value, props.today),
);

// 幅が狭い画面の全期間の表示では、線だけを描く
const isLineOnly = computed(() => props.mobile && period.value === "All");

const pointRadius = computed(() => {
  const { dates, values } = series.value;
  // 記録が1件だけのときは線が引けないため、点を残す
  const hasLine = values.filter((value) => value !== null).length > 1;
  if (isLineOnly.value && hasLine) return 0;
  return dates.length > 100 ? 2 : 4;
});

const chartData = computed(() => ({
  labels: series.value.dates,
  datasets: [
    {
      label: "Weight",
      data: series.value.values,
      // 記録のない日をまたいで、前後の記録をつなぐ
      spanGaps: true,
      borderColor: LINE_COLOR,
      borderWidth: 2,
      backgroundColor: LINE_COLOR,
      pointRadius: pointRadius.value,
      pointHoverRadius: 6,
    },
  ],
}));

// データとして加えると、記録のない日の上で、最も近い記録の代わりに目標が選ばれてしまうため、線だけを描く
const goalLinePlugin: Plugin<"line"> = {
  id: "goalLine",
  beforeDatasetsDraw: ({ ctx, chartArea, scales }: Chart<"line">) => {
    if (props.goal === undefined || !scales.y) return;
    const y = scales.y.getPixelForValue(props.goal);
    ctx.save();
    ctx.strokeStyle = GOAL_COLOR;
    ctx.lineWidth = 2;
    ctx.setLineDash([6, 4]);
    ctx.beginPath();
    ctx.moveTo(chartArea.left, y);
    ctx.lineTo(chartArea.right, y);
    ctx.stroke();
    ctx.restore();
  },
};

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: { duration: 0 },
  // 記録のない日の上でも、最も近い記録を表示する
  interaction: { mode: "nearest" as const, axis: "x" as const, intersect: false },
  scales: {
    x: {
      grid: { display: false },
      ticks: {
        display: !isLineOnly.value,
        maxTicksLimit: 8,
        maxRotation: 0,
        callback: (_: number | string, index: number, ticks: Tick[]) => {
          const date = series.value.dates[ticks[index]?.value ?? -1] ?? "";
          return props.mobile ? date.slice(5) : date;
        },
      },
    },
    y: {
      grace: "10%",
      // 目標の線が見えるよう、縦軸の範囲に含める
      suggestedMin: props.goal,
      suggestedMax: props.goal,
      grid: { color: "#e5e5e5" },
      ticks: {
        maxTicksLimit: 6,
        callback: (value: number | string) => formatWeight(Number(value)),
      },
    },
  },
  plugins: {
    legend: { display: false },
    tooltip: {
      callbacks: {
        label: (item: TooltipItem<"line">) =>
          ` ${formatWeight(item.parsed.y ?? 0)} kg`,
      },
    },
  },
}));
</script>
