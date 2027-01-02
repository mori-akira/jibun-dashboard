<template>
  <div>
    <div
      :class="[
        'flex items-center',
        mobile ? 'justify-between gap-1' : 'justify-center gap-4',
      ]"
    >
      <Button
        type="navigation"
        size="small"
        @click:button="month = addMonths(month, -1)"
      >
        <Icon name="tabler:chevron-left" class="text-base translate-y-0.5" />
        <span class="sr-only">Previous month</span>
      </Button>
      <span
        :class="[
          'shrink-0 text-center text-lg font-bold',
          mobile ? 'w-20' : 'w-24',
        ]"
        aria-live="polite"
        >{{ month }}</span
      >
      <Button
        type="navigation"
        size="small"
        :disabled="month >= currentMonth"
        @click:button="month = addMonths(month, 1)"
      >
        <Icon name="tabler:chevron-right" class="text-base translate-y-0.5" />
        <span class="sr-only">Next month</span>
      </Button>
      <Button
        type="navigation"
        size="small"
        :disabled="month === currentMonth"
        @click:button="month = currentMonth"
      >
        <span class="font-cursive">Today</span>
      </Button>
    </div>

    <table class="w-full mt-4 table-fixed border-collapse">
      <thead>
        <tr class="h-8 bg-gray-800 text-white font-cursive text-sm">
          <th
            v-for="day in WEEKDAYS"
            :key="day.label"
            :class="day.headerClass"
          >
            {{ day.label }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(week, index) in weeks" :key="index">
          <td
            v-for="(date, dayIndex) in week"
            :key="dayIndex"
            class="h-14 p-0 border border-[#ccc]"
          >
            <button
              v-if="date"
              type="button"
              :class="[
                'flex flex-col items-center w-full h-14 pt-1',
                date > today
                  ? 'opacity-35'
                  : 'hover:cursor-pointer hover:bg-indigo-50',
                { 'bg-indigo-100': date === today },
              ]"
              :disabled="date > today"
              :aria-label="getLabel(date)"
              :aria-current="date === today ? 'date' : undefined"
              @click="emit('click:date', date)"
            >
              <span :class="['text-xs', WEEKDAYS[dayIndex]?.dateClass]">{{
                Number(date.slice(8))
              }}</span>
              <span
                v-if="weightByDate.has(date)"
                :class="[
                  'font-bold',
                  { 'text-sm': mobile },
                  getWeightClass(date),
                ]"
                >{{ formatWeight(weightByDate.get(date)!) }}</span
              >
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import Button from "~/components/common/Button.vue";
import type { Weight } from "~/generated/api/client/api";
import { addMonths, getCalendarWeeks } from "~/utils/calendar";
import { formatWeight, getWeightChanges } from "~/utils/weight";

// 見出しは背景が暗いため、日付より明るい色にする
const WEEKDAYS: { label: string; headerClass?: string; dateClass?: string }[] =
  [
    { label: "Sun", headerClass: "text-red-400", dateClass: "text-red-600" },
    { label: "Mon" },
    { label: "Tue" },
    { label: "Wed" },
    { label: "Thu" },
    { label: "Fri" },
    { label: "Sat", headerClass: "text-blue-400", dateClass: "text-blue-600" },
  ];

const props = defineProps<{
  weights: Weight[];
  /** 今日の日付（yyyy-MM-dd）。これより後の日は選べない */
  today: string;
  /** 幅が狭い画面向けに、体重の文字を小さくし、月の操作を詰めて並べる */
  mobile?: boolean;
}>();

const emit = defineEmits<{
  (event: "click:date", date: string): void;
}>();

const currentMonth = computed(() => props.today.slice(0, 7));
const month = ref(currentMonth.value);
const weeks = computed(() => getCalendarWeeks(month.value));

const weightByDate = computed(
  () => new Map(props.weights.map((w) => [w.targetDate, w.weight])),
);

// 直前の記録より増えたら赤、減ったら青にする
const changes = computed(() => getWeightChanges(props.weights));
const getWeightClass = (date: string) => {
  const change = changes.value.get(date) ?? 0;
  if (change > 0) return "text-red-700";
  return change < 0 ? "text-blue-700" : "text-black";
};

const getLabel = (date: string) => {
  const weight = weightByDate.value.get(date);
  return weight === undefined ? date : `${date} ${formatWeight(weight)} kg`;
};
</script>
