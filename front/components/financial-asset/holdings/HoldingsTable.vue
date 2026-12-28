<template>
  <DataTable
    :rows="rows"
    :column-defs="displayColumnDefs"
    :is-loading="isLoading"
    :init-sort-state="{ column: 'valuation', direction: 'desc' }"
    :row-clickable="!editable"
    :table-class="compact ? undefined : 'min-w-[60rem]'"
    :header-class="
      [
        'font-cursive h-8 bg-gray-800 text-white',
        compact ? '!px-1 text-[0.8rem]' : '',
      ].join(' ')
    "
    :body-class="compact ? 'h-12 text-[0.8rem]' : 'h-12'"
    @click:row="(row) => emit('click:row', row.securityId)"
  >
    <template #cell-price="{ row }">
      {{ row.price.toLocaleString() }}
      <div class="text-xs">
        {{ formatSignedNumber(row.price - row.unitCost) }}
      </div>
    </template>
    <template #cell-profitLoss="{ row }">
      {{ formatSignedYen(row.profitLoss) }}
      <div class="text-xs">{{ formatRate(row.profitRate, true) }}</div>
    </template>
    <template #cell-quantity="{ row }">
      {{ row.quantity.toLocaleString() }}
    </template>
    <template #cell-unitCost="{ row }">
      {{ row.unitCost.toLocaleString() }}
    </template>
    <template #cell-valuation="{ row }">
      {{ formatYen(row.valuation) }}
    </template>
  </DataTable>
</template>

<script setup lang="ts">
import DataTable from "~/components/common/DataTable.vue";
import type { ColumnDef } from "~/components/common/DataTable.vue";
import {
  formatRate,
  formatSignedNumber,
  formatSignedYen,
  formatYen,
  getProfitClass,
} from "~/utils/financialAsset";
import type { SecurityHolding } from "~/utils/financialAsset";

const props = defineProps<{
  securities: SecurityHolding[];
  isLoading?: boolean;
  /** 幅の狭い画面用に、銘柄名・評価額・損益だけを表示する */
  compact?: boolean;
  /** 行のクリックの代わりに、編集ボタンを表示する */
  editable?: boolean;
}>();

const emit = defineEmits<{
  (event: "click:row" | "click:edit", securityId: string): void;
}>();

type Row = Omit<SecurityHolding, "code"> & { code?: string };

// コードのない銘柄は undefined にして、並び順によらず最後にする
const rows = computed<Row[]>(() =>
  props.securities.map((s) => ({ ...s, code: s.code || undefined })),
);

const columnDefs: ColumnDef<Row>[] = [
  {
    field: "code",
    header: "Code",
    sortable: true,
    headerClass: "w-24",
    bodyClass: "text-center",
  },
  { field: "name", header: "Name", sortable: true },
  {
    field: "quantity",
    header: "Quantity",
    sortable: true,
    headerClass: "w-32",
    bodyClass: "text-right",
  },
  {
    field: "unitCost",
    header: "Unit Cost",
    sortable: true,
    headerClass: "w-34",
    bodyClass: "text-right",
  },
  {
    field: "price",
    header: "Price",
    sortable: true,
    headerClass: "w-28",
    bodyClass: "text-right",
    bodyClassFunction: (_, row) => getProfitClass(row.price - row.unitCost),
  },
  {
    field: "valuation",
    header: "Valuation",
    sortable: true,
    headerClass: "w-36",
    bodyClass: "text-right",
  },
  {
    field: "profitLoss",
    header: "Profit / Loss",
    sortable: true,
    headerClass: "w-40",
    bodyClass: "text-right",
    bodyClassFunction: (_, row) => getProfitClass(row.profitLoss),
  },
];

const compactColumnDefs = columnDefs
  .filter(({ field }) =>
    ["name", "valuation", "profitLoss"].includes(field ?? ""),
  )
  .map((def) => ({
    ...def,
    headerClass: def.field === "name" ? undefined : "w-24",
  }));

const editColumnDef: ColumnDef<Row> = {
  header: "Action",
  actionButtons: ["edit"],
  onClickEdit: (row) => emit("click:edit", row.securityId),
  headerClass: "w-24",
  iconClass: "w-5 h-5 text-indigo-700 translate-y-1",
};
const displayColumnDefs = computed(() => {
  if (props.compact) {
    return compactColumnDefs;
  }
  return props.editable ? [...columnDefs, editColumnDef] : columnDefs;
});
</script>
