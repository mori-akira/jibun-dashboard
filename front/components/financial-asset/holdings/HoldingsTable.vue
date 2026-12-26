<template>
  <div :class="wrapperClass">
    <table class="w-full min-w-[56rem] table-fixed">
      <thead>
        <tr class="font-cursive h-10 bg-gray-800 text-white">
          <th
            v-for="column in columns"
            :key="column.label"
            :class="['px-2 border-l border-white', column.class]"
            :aria-sort="
              column.sortKey && column.sortKey === sortKey
                ? sortDirection === 'asc'
                  ? 'ascending'
                  : 'descending'
                : undefined
            "
          >
            <button
              v-if="column.sortKey"
              type="button"
              class="cursor-pointer hover:text-[#bbb]"
              @click="onSort(column.sortKey)"
            >
              {{ column.label }}
              <Icon
                :name="
                  sortDirection === 'asc'
                    ? 'tabler:triangle-filled'
                    : 'tabler:triangle-inverted-filled'
                "
                :class="[
                  'text-[0.6rem]',
                  { invisible: column.sortKey !== sortKey },
                ]"
              />
            </button>
            <template v-else>{{ column.label }}</template>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="s in sorted"
          :key="s.securityId"
          class="h-12 cursor-pointer hover:bg-[#efe] border-b border-[#333]"
          @click="emit('click:row', s)"
        >
          <td class="px-2 text-center">{{ s.code }}</td>
          <td class="px-2 py-1">{{ s.name }}</td>
          <td class="px-2 text-right">{{ s.quantity.toLocaleString() }}</td>
          <td class="px-2 text-right">{{ s.unitCost.toLocaleString() }}</td>
          <td
            :class="['px-2 text-right', getProfitClass(s.price - s.unitCost)]"
          >
            {{ s.price.toLocaleString() }}
            <div class="text-xs">
              {{ formatSignedNumber(s.price - s.unitCost) }}
            </div>
          </td>
          <td class="px-2 text-right">{{ formatYen(s.valuation) }}</td>
          <td :class="['px-2 text-right', getProfitClass(s.profitLoss)]">
            {{ formatSignedYen(s.profitLoss) }}
            <div class="text-xs">{{ formatRate(s.profitRate, true) }}</div>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="securities.length === 0" class="text-center p-4 border-b">
      No Item
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  formatRate,
  formatSignedNumber,
  formatSignedYen,
  formatYen,
  getProfitClass,
  sortSecurities,
} from "~/utils/financialAsset";
import type { SecurityHolding, SecuritySortKey } from "~/utils/financialAsset";

const props = defineProps<{
  securities: SecurityHolding[];
  wrapperClass?: string;
}>();

const emit = defineEmits<{
  (event: "click:row", security: SecurityHolding): void;
}>();

const columns: { label: string; class?: string; sortKey?: SecuritySortKey }[] =
  [
    { label: "Code", class: "w-20", sortKey: "code" },
    { label: "Name", sortKey: "name" },
    { label: "Quantity", class: "w-24" },
    { label: "Unit Cost", class: "w-24" },
    { label: "Price", class: "w-32" },
    { label: "Valuation", class: "w-32", sortKey: "valuation" },
    { label: "Profit / Loss", class: "w-36", sortKey: "profitLoss" },
  ];

const sortKey = ref<SecuritySortKey>("valuation");
const sortDirection = ref<"asc" | "desc">("desc");
const onSort = (key: SecuritySortKey) => {
  if (sortKey.value === key) {
    sortDirection.value = sortDirection.value === "asc" ? "desc" : "asc";
    return;
  }
  sortKey.value = key;
  // 金額は大きい順、それ以外は昇順から始める
  sortDirection.value =
    key === "valuation" || key === "profitLoss" ? "desc" : "asc";
};
const sorted = computed(() =>
  sortSecurities(props.securities, sortKey.value, sortDirection.value),
);
</script>
