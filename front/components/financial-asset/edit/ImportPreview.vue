<template>
  <div>
    <div class="flex flex-wrap items-center gap-x-8 gap-y-2 mt-4">
      <span class="font-bold">{{ accountLabels[account] }}</span>
      <span>{{ rows.length }} holdings</span>
      <span>
        <span class="font-cursive">Valuation</span>
        <span class="font-bold ml-2">{{ formatYen(totals.valuation) }}</span>
      </span>
      <span>
        <span class="font-cursive">Profit / Loss</span>
        <span :class="['font-bold ml-2', profitClass(totals.profitLoss)]">{{
          formatSignedYen(totals.profitLoss)
        }}</span>
      </span>
    </div>

    <DataTable
      :rows="rows"
      :column-defs="columnDefs"
      wrapper-class="mt-4"
      table-class="min-w-[66rem]"
      header-class="font-cursive h-8 bg-gray-800 text-white"
    />
    <p class="mt-2 text-sm text-gray-600">
      The unit cost and price of funds are per 10,000 units.
    </p>
  </div>
</template>

<script setup lang="ts">
import type {
  FinancialAssetAccount,
  FinancialAssetSnapshotHolding,
} from "~/generated/api/client";
import DataTable from "~/components/common/DataTable.vue";
import type { ColumnDef } from "~/components/common/DataTable.vue";
import {
  accountLabels,
  assetTypeLabels,
  calcAmount,
  depositTypeLabels,
} from "~/utils/financialAsset";

const props = defineProps<{
  account: FinancialAssetAccount;
  holdings: FinancialAssetSnapshotHolding[];
}>();

type Row = {
  code: string;
  name: string;
  assetType: string;
  depositType: string;
  quantity: string;
  unitCost: string;
  price: string;
  valuation: string;
  profitLoss: string;
  profitLossValue: number;
};

const formatYen = (value: number) => `￥${value.toLocaleString()}`;
const formatSignedYen = (value: number) =>
  `${value > 0 ? "+" : value < 0 ? "-" : ""}${formatYen(Math.abs(value))}`;
const profitClass = (value: number) =>
  value > 0 ? "text-green-700" : value < 0 ? "text-red-700" : "";

const amounts = computed(() =>
  props.holdings.map((h) => {
    const valuation = calcAmount(h.quantity, h.price, h.assetType);
    const cost = calcAmount(h.quantity, h.unitCost, h.assetType);
    return { valuation, profitLoss: valuation - cost };
  }),
);

const totals = computed(() =>
  amounts.value.reduce(
    (sum, a) => ({
      valuation: sum.valuation + a.valuation,
      profitLoss: sum.profitLoss + a.profitLoss,
    }),
    { valuation: 0, profitLoss: 0 },
  ),
);

const rows = computed<Row[]>(() =>
  props.holdings.map((h, i) => {
    const { valuation, profitLoss } = amounts.value[i]!;
    return {
      code: h.code ?? "",
      name: h.name,
      assetType: assetTypeLabels[h.assetType],
      depositType: depositTypeLabels[h.depositType],
      quantity: h.quantity.toLocaleString(),
      unitCost: h.unitCost.toLocaleString(),
      price: h.price.toLocaleString(),
      valuation: formatYen(valuation),
      profitLoss: formatSignedYen(profitLoss),
      profitLossValue: profitLoss,
    };
  }),
);

const columnDefs: ColumnDef<Row>[] = [
  {
    field: "code",
    header: "Code",
    headerClass: "w-20",
    bodyClass: "text-center",
  },
  { field: "name", header: "Name" },
  {
    field: "assetType",
    header: "Type",
    headerClass: "w-20",
    bodyClass: "text-center",
  },
  {
    field: "depositType",
    header: "Deposit",
    headerClass: "w-36",
    bodyClass: "text-center",
  },
  {
    field: "quantity",
    header: "Quantity",
    headerClass: "w-28",
    bodyClass: "text-right",
  },
  {
    field: "unitCost",
    header: "Unit Cost",
    headerClass: "w-28",
    bodyClass: "text-right",
  },
  {
    field: "price",
    header: "Price",
    headerClass: "w-24",
    bodyClass: "text-right",
  },
  {
    field: "valuation",
    header: "Valuation",
    headerClass: "w-28",
    bodyClass: "text-right",
  },
  {
    field: "profitLoss",
    header: "Profit / Loss",
    headerClass: "w-36",
    bodyClass: "text-right",
    bodyClassFunction: (_, row) => profitClass(row.profitLossValue),
  },
];
</script>
