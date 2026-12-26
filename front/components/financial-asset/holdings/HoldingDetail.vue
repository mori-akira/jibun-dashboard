<template>
  <div class="w-[80vw] max-w-3xl max-h-[85vh] overflow-y-auto">
    <InformationForm
      :item="item"
      :item-defs="itemDefs"
      wrapper-class="flex flex-col items-center"
      label-class="bg-gray-800 text-white w-1/3 font-cursive"
      item-class="bg-gray-200 w-2/3 !whitespace-normal"
    />

    <!-- 幅の狭い画面では、内訳の表だけを横にスクロールする -->
    <div v-if="security.details.length > 1" class="mt-4 overflow-x-auto">
      <table class="w-full whitespace-nowrap max-md:text-sm">
        <thead>
          <tr class="font-cursive h-8 bg-gray-800 text-white">
            <th class="px-2">Account</th>
            <th class="px-2 border-l border-white">Deposit</th>
            <th class="px-2 border-l border-white">Quantity</th>
            <th class="px-2 border-l border-white">Unit Cost</th>
            <th class="px-2 border-l border-white">Valuation</th>
            <th class="px-2 border-l border-white">Profit / Loss</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="d in security.details"
            :key="`${d.account}-${d.depositType}`"
            class="h-12 border-b border-[#333]"
          >
            <td class="px-2 text-center">{{ accountLabels[d.account] }}</td>
            <td class="px-2 text-center">
              {{ depositTypeLabels[d.depositType] }}
            </td>
            <td class="px-2 text-right">{{ d.quantity.toLocaleString() }}</td>
            <td class="px-2 text-right">{{ d.unitCost.toLocaleString() }}</td>
            <td class="px-2 text-right">{{ formatYen(d.valuationAmount) }}</td>
            <td :class="['px-2 text-right', getProfitClass(d.profitLoss)]">
              {{ formatSignedYen(d.profitLoss) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import InformationForm from "~/components/common/InformationForm.vue";
import type { ItemDef } from "~/components/common/InformationForm.vue";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
  formatRate,
  formatSignedNumber,
  formatSignedYen,
  formatYen,
  getProfitClass,
} from "~/utils/financialAsset";
import type { SecurityHolding } from "~/utils/financialAsset";

const props = defineProps<{
  security: SecurityHolding;
}>();

const item = computed(() => {
  const s = props.security;
  const deposits = new Map<string, string[]>();
  for (const d of s.details) {
    const account = accountLabels[d.account];
    deposits.set(account, [
      ...(deposits.get(account) ?? []),
      depositTypeLabels[d.depositType],
    ]);
  }
  // 投資信託の単価は1万口あたり
  const unit = s.assetType === "fund" ? " / 10,000" : "";
  return {
    name: s.code ? `${s.code} / ${s.name}` : s.name,
    assetType: assetTypeLabels[s.assetType],
    // 口座ごとに1行
    account: [...deposits]
      .map(([account, labels]) => `${account} / ${labels.join(", ")}`)
      .join("\n"),
    cost: `${formatYen(s.valuation - s.profitLoss)} (${formatYen(
      s.unitCost,
    )} * ${s.quantity.toLocaleString()}${unit})`,
    price: `${s.price.toLocaleString()} (${formatSignedNumber(
      s.price - s.unitCost,
    )})`,
    valuation: `${formatYen(s.valuation)} (${formatSignedYen(
      s.profitLoss,
    )} / ${formatRate(s.profitRate, true)})`,
    share: formatRate(s.share),
  };
});

const itemDefs: ItemDef[] = [
  { field: "name", label: "Code / Name", skipIfNull: true },
  { field: "assetType", label: "Type", skipIfNull: true },
  {
    field: "account",
    label: "Account / Deposit",
    skipIfNull: true,
    itemType: "multiline",
  },
  { field: "cost", label: "Cost", skipIfNull: true },
  {
    field: "price",
    label: "Price",
    skipIfNull: true,
    itemClassFunction: () =>
      getProfitClass(props.security.price - props.security.unitCost),
  },
  {
    field: "valuation",
    label: "Valuation",
    skipIfNull: true,
    itemClassFunction: () => getProfitClass(props.security.profitLoss),
  },
  { field: "share", label: "Share", skipIfNull: true },
];
</script>
