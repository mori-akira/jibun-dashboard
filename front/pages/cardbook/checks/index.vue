<template>
  <div>
    <Breadcrumb
      :items="[
        { text: 'Cardbook', iconName: 'tabler:books', link: '/cardbook' },
        { text: 'Checks', iconName: 'tabler:shield-check' },
      ]"
    />

    <PanelStack>
      <Panel>
        <MultiOptionSelector
          label="Severity"
          :options="['HIGH', 'MEDIUM', 'LOW']"
          :values="['HIGH', 'MEDIUM', 'LOW']"
          :selected-options="selectedSeverities"
          wrapper-class="m-4 flex justify-start items-center"
          label-class="w-32 font-cursive"
          @click:value="onClickSeverity"
        />
        <MultiOptionSelector
          label="Status"
          :options="['UNCHECKED', 'CHECKED']"
          :values="['UNCHECKED', 'CHECKED']"
          :selected-options="selectedStatuses"
          wrapper-class="m-4 flex justify-start items-center"
          label-class="w-32 font-cursive"
          @click:value="onClickStatus"
        />
        <DatePickerFromTo
          label="Checked At"
          :date-from="checkedAtFrom"
          :date-to="checkedAtTo"
          wrapper-class="m-4"
          label-class="w-32 font-cursive"
          pickers-wrapper-class="min-w-96 w-1/2 ml-4"
          @change:from="onChangeCheckedAtFrom"
          @change:to="onChangeCheckedAtTo"
        />
      </Panel>

      <Panel wrapper-class="overflow-x-auto">
        <h3>
          <Icon name="tabler:list" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Check Results</span>
        </h3>
        <DataTable
          :rows="rows"
          :column-defs="columnDefs"
          :is-loading="isLoading"
          row-clickable
          :init-sort-state="initSortState"
          :page-size="paginationPageSize"
          wrapper-class="min-w-192 flex justify-center mt-4 ml-10 mr-10"
          header-class="font-cursive h-8 bg-gray-800 text-white"
          @click:row="onClickRow"
        >
          <template #cell-severity="{ row }">
            <span
              :class="[
                'py-[0.2rem] px-2 text-[0.8rem] text-white rounded-lg',
                severityClass((row as CheckResultRow).severity),
              ]"
              >{{ (row as CheckResultRow).severity }}</span
            >
          </template>
          <template #cell-status="{ row }">
            <span
              :class="[
                'py-[0.2rem] px-2 text-[0.8rem] text-white rounded-lg',
                statusClass((row as CheckResultRow).status),
              ]"
              >{{ (row as CheckResultRow).status }}</span
            >
          </template>
        </DataTable>
      </Panel>
    </PanelStack>

    <ModalWindow
      :show-modal="selectedResult !== null"
      modal-box-class="w-[60vw] max-w-3xl max-h-[80vh] overflow-y-auto"
      @close="selectedResult = null"
    >
      <template v-if="selectedResult">
        <div class="relative">
          <div class="flex justify-end">
            <IconButton
              type="cancel"
              icon-class="w-6 h-6"
              @click:button="selectedResult = null"
            />
          </div>

          <div class="flex flex-col gap-2 mx-4 mb-4">
            <div class="flex items-center justify-between">
              <span class="font-bold">{{ selectedResult.front }}</span>
              <span class="text-sm text-gray-500 ml-auto"
                >Checked: {{ formatToJST(selectedResult.checkedAt) }}</span
              >
            </div>
            <div class="text-sm text-gray-500">
              {{ cardbookNameMap.get(selectedResult.cardbookId ?? "") ?? "" }}
            </div>
            <div class="flex flex-wrap gap-2 items-center">
              <span
                :class="[
                  'py-[0.2rem] px-2 text-[0.8rem] text-white rounded-lg',
                  severityClass(selectedResult.severity),
                ]"
                >{{ selectedResult.severity }}</span
              >
              <span
                :class="[
                  'py-[0.2rem] px-2 text-[0.8rem] text-white rounded-lg',
                  statusClass(selectedResult.status),
                ]"
                >{{ selectedResult.status }}</span
              >
            </div>
          </div>

          <div class="mx-4 mt-8">
            <hr class="flex-1 border-t-2 border-gray-300" />
          </div>

          <div
            class="markdown-body bg-gray-50 rounded p-4 text-sm leading-relaxed"
            v-html="renderedReport"
          />

          <div
            v-if="selectedResult.status === 'UNCHECKED'"
            class="flex justify-end mt-4"
          >
            <Button type="action" size="small" @click:button="onMarkAsChecked">
              <Icon
                name="tabler:circle-check"
                class="text-base translate-y-0.5"
              />
              <span class="font-cursive ml-2">Mark as Checked</span>
            </Button>
          </div>
        </div>
      </template>
    </ModalWindow>
  </div>
</template>

<script setup lang="ts">
import type { CardbookCheckResult } from "~/generated/api/client/api";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import Button from "~/components/common/Button.vue";
import IconButton from "~/components/common/IconButton.vue";
import DataTable from "~/components/common/DataTable.vue";
import type { ColumnDef, SortDef } from "~/components/common/DataTable.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import DatePickerFromTo from "~/components/common/DatePickerFromTo.vue";
import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import { useCommonStore } from "~/stores/common";
import { useCardbookStore } from "~/stores/cardbook";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { getErrorMessage } from "~/utils/error";
import { formatToJST } from "~/utils/date";
import { marked } from "marked";
import DOMPurify from "dompurify";

const commonStore = useCommonStore();
const cardbookStore = useCardbookStore();
const { isLoading, withLoading } = useLoadingQueue();

const selectedSeverities = ref<string[]>([]);
const selectedStatuses = ref<string[]>([]);
const checkedAtFrom = ref<string | undefined>(undefined);
const checkedAtTo = ref<string | undefined>(undefined);

const fetchCheckResults = async () => {
  await withLoading(async () => {
    try {
      await cardbookStore.fetchCheckResults(
        undefined,
        checkedAtFrom.value,
        checkedAtTo.value,
        selectedSeverities.value,
        selectedStatuses.value,
      );
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    }
  });
};

onMounted(async () => {
  await withLoading(async () => {
    try {
      await Promise.all([
        cardbookStore.fetchCardbooks(),
        cardbookStore.fetchCheckResults(
          undefined,
          checkedAtFrom.value,
          checkedAtTo.value,
          selectedSeverities.value,
          selectedStatuses.value,
        ),
      ]);
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    }
  });
});

const cardbookNameMap = computed(() => {
  const map = new Map<string, string>();
  (cardbookStore.cardbooks ?? []).forEach((cb) => {
    if (cb.cardbookId) map.set(cb.cardbookId, cb.name);
  });
  return map;
});

const toggle = (arr: string[], value: string) =>
  arr.includes(value) ? arr.filter((v) => v !== value) : [...arr, value];

const onClickSeverity = async (value: string) => {
  selectedSeverities.value = toggle(selectedSeverities.value, value);
  await fetchCheckResults();
};

const onClickStatus = async (value: string) => {
  selectedStatuses.value = toggle(selectedStatuses.value, value);
  await fetchCheckResults();
};

const onChangeCheckedAtFrom = async (value: string | undefined) => {
  checkedAtFrom.value = value;
  await fetchCheckResults();
};

const onChangeCheckedAtTo = async (value: string | undefined) => {
  checkedAtTo.value = value;
  await fetchCheckResults();
};

type CheckResultRow = CardbookCheckResult & {
  index: number;
  cardbookName: string;
} & Record<string, unknown>;

const columnDefs: ColumnDef<CheckResultRow>[] = [
  {
    field: "index",
    header: "",
    sortable: true,
    headerClass: "w-8",
    bodyClass: "text-center h-12",
  },
  {
    field: "cardbookName",
    header: "Cardbook",
    sortable: true,
    headerClass: "w-48",
    bodyClass: "h-12 truncate",
  },
  {
    field: "front",
    header: "Card",
    sortable: true,
    headerClass: "w-64",
    bodyClass: "h-12 truncate",
  },
  {
    field: "severity",
    header: "Severity",
    sortable: true,
    headerClass: "w-28",
    bodyClass: "h-12 text-center",
  },
  {
    field: "status",
    header: "Status",
    sortable: true,
    headerClass: "w-28",
    bodyClass: "h-12 text-center",
  },
  {
    field: "checkedAt",
    header: "Checked At",
    sortable: true,
    headerClass: "w-48",
    bodyClass: "h-12 text-sm text-center",
  },
];

const rows = computed<CheckResultRow[]>(() =>
  (cardbookStore.checkResults ?? []).map((r, i) => ({
    ...r,
    index: i + 1,
    cardbookName: cardbookNameMap.value.get(r.cardbookId ?? "") ?? "",
    checkedAt: formatToJST(r.checkedAt),
  })),
);

const initSortState: SortDef<CheckResultRow> = {
  column: "checkedAt",
  direction: "desc",
};

const paginationPageSize = computed(() =>
  rows.value.length > 100 ? [100, 300, 500] : undefined,
);

const severityClass = (severity: string | undefined) => {
  if (severity === "HIGH") return "bg-red-500";
  if (severity === "MEDIUM") return "bg-yellow-500";
  return "bg-blue-400";
};

const statusClass = (status: string | undefined) =>
  status === "UNCHECKED" ? "bg-gray-400" : "bg-green-500";

const selectedResult = ref<CardbookCheckResult | null>(null);

const renderedReport = computed(() =>
  selectedResult.value?.report
    ? DOMPurify.sanitize(marked(selectedResult.value.report) as string)
    : "",
);

const onClickRow = (row: CheckResultRow) => {
  const found = cardbookStore.checkResults?.find(
    (r) => r.cardbookCheckResultId === row.cardbookCheckResultId,
  );
  selectedResult.value = found ?? null;
};

const onMarkAsChecked = async () => {
  if (!selectedResult.value?.cardbookCheckResultId) return;
  const loadingId = commonStore.addLoadingQueue();
  try {
    await cardbookStore.updateCheckResultStatus(
      selectedResult.value.cardbookCheckResultId,
      { status: "CHECKED" },
    );
    await fetchCheckResults();
    selectedResult.value = null;
  } catch (err) {
    console.error(err);
    commonStore.addErrorMessage(getErrorMessage(err));
  } finally {
    commonStore.deleteLoadingQueue(loadingId);
  }
};
</script>
