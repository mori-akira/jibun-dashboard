<template>
  <div :class="wrapperClass">
    <table class="w-full min-w-[66rem] table-fixed">
      <thead>
        <tr class="font-cursive h-10 bg-gray-800 text-white">
          <th class="w-10"><span class="sr-only">Detail</span></th>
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
        <template v-for="s in sorted" :key="s.securityId">
          <tr
            class="h-12 cursor-pointer hover:bg-[#efe] border-b border-[#333]"
            @click="toggle(s.securityId)"
          >
            <td class="text-center">
              <button
                type="button"
                class="cursor-pointer p-1"
                :aria-label="`Detail of ${s.name}`"
                :aria-expanded="opened.has(s.securityId)"
                @click.stop="toggle(s.securityId)"
              >
                <Icon
                  name="tabler:triangle-inverted-filled"
                  :class="[
                    'text-[0.7rem] transition',
                    { '-rotate-90': !opened.has(s.securityId) },
                  ]"
                />
              </button>
            </td>
            <td class="px-2 text-center">{{ s.code }}</td>
            <td class="px-2 py-1">{{ s.name }}</td>
            <td class="px-2 text-center">{{ assetTypeLabels[s.assetType] }}</td>
            <td class="px-2 text-right">{{ s.quantity.toLocaleString() }}</td>
            <td class="px-2 text-right">{{ s.unitCost.toLocaleString() }}</td>
            <td class="px-2 text-right">
              {{ s.price.toLocaleString() }}
              <div class="text-xs text-gray-600">
                {{ s.priceDate }} {{ priceSourceLabels[s.priceSource] }}
              </div>
            </td>
            <td class="px-2 text-right">{{ formatYen(s.valuation) }}</td>
            <td :class="['px-2 text-right', getProfitClass(s.profitLoss)]">
              {{ formatSignedYen(s.profitLoss) }}
              <div class="text-xs">{{ formatRate(s.profitRate, true) }}</div>
            </td>
            <td class="px-2 text-right">{{ formatRate(s.share) }}</td>
          </tr>
          <tr v-if="opened.has(s.securityId)" class="border-b border-[#333]">
            <td :colspan="columns.length + 1" class="bg-gray-100 px-10 py-3">
              <table class="w-full">
                <thead>
                  <tr class="font-cursive text-sm border-b border-[#999]">
                    <th class="px-2 text-left">Account</th>
                    <th class="px-2 text-left">Deposit</th>
                    <th class="px-2 text-right">Quantity</th>
                    <th class="px-2 text-right">Unit Cost</th>
                    <th class="px-2 text-right">Cost</th>
                    <th class="px-2 text-right">Valuation</th>
                    <th class="px-2 text-right">Profit / Loss</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="d in s.details"
                    :key="`${d.account}-${d.depositType}`"
                    class="h-12"
                  >
                    <td class="px-2">{{ accountLabels[d.account] }}</td>
                    <td class="px-2">{{ depositTypeLabels[d.depositType] }}</td>
                    <td class="px-2 text-right">
                      {{ d.quantity.toLocaleString() }}
                    </td>
                    <td class="px-2 text-right">
                      {{ d.unitCost.toLocaleString() }}
                    </td>
                    <td class="px-2 text-right">
                      {{ formatYen(d.costAmount) }}
                    </td>
                    <td class="px-2 text-right">
                      {{ formatYen(d.valuationAmount) }}
                    </td>
                    <td
                      :class="['px-2 text-right', getProfitClass(d.profitLoss)]"
                    >
                      {{ formatSignedYen(d.profitLoss) }}
                    </td>
                  </tr>
                </tbody>
              </table>
              <!-- 投資信託は単価の単位が違うため、株式・ETF との間では変更できない -->
              <SelectBox
                v-if="s.assetType !== 'fund'"
                :key="`${s.securityId}-${s.assetType}-${selectVersion}`"
                label="Type"
                :value="s.assetType"
                :options="[
                  { label: assetTypeLabels.stock, value: 'stock' },
                  { label: assetTypeLabels.etf, value: 'etf' },
                ]"
                wrapper-class="mt-3 items-center"
                label-class="font-cursive"
                @change:value="
                  (value) => emit('change:assetType', s, value as FinancialAssetType)
                "
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>
    <div v-if="securities.length === 0" class="text-center p-4 border-b">
      No Item
    </div>
    <p class="mt-2 text-sm text-gray-600">
      The unit cost and price of funds are per 10,000 units.
    </p>
  </div>
</template>

<script setup lang="ts">
import type { FinancialAssetType } from "~/generated/api/client";
import SelectBox from "~/components/common/SelectBox.vue";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
  formatRate,
  formatSignedYen,
  formatYen,
  getProfitClass,
  priceSourceLabels,
  sortSecurities,
} from "~/utils/financialAsset";
import type { SecurityHolding, SecuritySortKey } from "~/utils/financialAsset";

const props = defineProps<{
  securities: SecurityHolding[];
  /** 種別の変更に失敗したときに増やすと、選択を元の値に戻す */
  selectVersion?: number;
  wrapperClass?: string;
}>();

const emit = defineEmits<{
  (
    event: "change:assetType",
    security: SecurityHolding,
    assetType: FinancialAssetType,
  ): void;
}>();

const columns: { label: string; class?: string; sortKey?: SecuritySortKey }[] =
  [
    { label: "Code", class: "w-20", sortKey: "code" },
    { label: "Name", sortKey: "name" },
    { label: "Type", class: "w-20", sortKey: "assetType" },
    { label: "Quantity", class: "w-24" },
    { label: "Unit Cost", class: "w-24" },
    { label: "Price", class: "w-32" },
    { label: "Valuation", class: "w-32", sortKey: "valuation" },
    { label: "Profit / Loss", class: "w-36", sortKey: "profitLoss" },
    { label: "Share", class: "w-20" },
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

const opened = ref(new Set<string>());
const toggle = (securityId: string) => {
  if (!opened.value.delete(securityId)) {
    opened.value.add(securityId);
  }
};
</script>
