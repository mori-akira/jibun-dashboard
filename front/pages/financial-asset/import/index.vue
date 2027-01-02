<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[
          {
            text: 'Financial Asset',
            iconName: 'tabler:chart-pie',
            link: '/financial-asset',
          },
          { text: 'Import', iconName: 'tabler:file-import' },
        ]"
      />
      <div class="flex items-center mr-4">
        <Button
          type="navigation"
          size="small"
          button-class="w-32"
          @click:button="() => navigateTo('/financial-asset/holdings')"
        >
          <Icon name="tabler:list" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Holdings</span>
        </Button>
      </div>
    </div>

    <PanelStack>
      <Panel wrapper-class="overflow-x-auto">
        <h3>
          <Icon name="tabler:file-import" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Import CSV</span>
        </h3>

        <template v-if="!target">
          <FileUploader
            wrapper-class="mt-4 h-41 flex-col"
            @upload="onSelectFile"
          >
            <div class="w-full flex justify-center">
              <Icon name="tabler:drag-drop" class="adjust-icon-2" />
              <span class="ml-2">Drag And Drop Holdings CSV Here</span>
            </div>
            <div class="w-full flex justify-center mt-2">
              <Icon name="tabler:hand-click" class="adjust-icon-2" />
              <span class="ml-2">Or Click Here To Select One</span>
            </div>
          </FileUploader>
          <MessageBox v-if="fileError" type="error" wrapper-class="mt-4 p-2">
            <Icon
              name="tabler:exclamation-circle-filled"
              class="text-2xl text-red-800 shrink-0"
            />
            <span class="pl-2 text-red-800" role="alert">{{ fileError }}</span>
          </MessageBox>
        </template>

        <template v-else>
          <ImportPreview
            :account="target.account"
            :holdings="target.holdings"
          />

          <div class="flex flex-wrap items-start gap-4 mt-6">
            <div>
              <DatePicker
                label="Base Date"
                required
                :date="baseDate"
                label-class="w-24 font-cursive"
                pickers-wrapper-class="w-44"
                @change:date="(value) => (baseDate = value)"
              />
              <p
                v-if="baseDateError"
                class="mt-1 text-[#f33] text-[0.8rem]"
                role="alert"
              >
                {{ baseDateError }}
              </p>
            </div>
            <Button type="default" @click:button="clearTarget">Cancel</Button>
            <Button
              type="action"
              :disabled="!!baseDateError"
              @click:button="onImport"
            >
              <Icon name="tabler:database-share" class="adjust-icon-4" />
              <span class="ml-2">Import</span>
            </Button>
          </div>
        </template>
      </Panel>

      <Panel wrapper-class="overflow-x-auto">
        <h3>
          <Icon name="tabler:history" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Import History</span>
        </h3>
        <DataTable
          :rows="historyRows"
          :column-defs="historyColumnDefs"
          :init-sort-state="{ column: 'importedAt', direction: 'desc' }"
          :is-loading="isLoading"
          :page-size="paginationPageSize"
          wrapper-class="mt-4"
          header-class="font-cursive h-8 bg-gray-800 text-white"
          body-class="h-12"
        />
      </Panel>
    </PanelStack>

    <Dialog
      :show-dialog="showInfoDialog"
      type="info"
      :message="infoDialogMessage"
      button-type="ok"
      @click:ok="onInfoOk"
      @close="onInfoOk"
    />

    <Dialog
      :show-dialog="showConfirmDialog"
      type="confirm"
      :message="confirmDialogMessage"
      button-type="yesNo"
      @click:yes="onConfirmYes"
      @click:no="onConfirmNo"
      @close="onConfirmNo"
    />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";

import type { FinancialAssetSnapshot } from "~/generated/api/client";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import DataTable from "~/components/common/DataTable.vue";
import type { ColumnDef } from "~/components/common/DataTable.vue";
import DatePicker from "~/components/common/DatePicker.vue";
import Dialog from "~/components/common/Dialog.vue";
import FileUploader from "~/components/common/FileUploader.vue";
import MessageBox from "~/components/common/MessageBox.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import ImportPreview from "~/components/financial-asset/import/ImportPreview.vue";
import {
  useConfirmDialog,
  useInfoDialog,
} from "~/composables/common/useDialog";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { withErrorHandling } from "~/utils/api-call";
import { decodeJapaneseText } from "~/utils/csv";
import { formatToJST } from "~/utils/date";
import { getErrorMessage } from "~/utils/error";
import { accountLabels } from "~/utils/financialAsset";
import {
  getDefaultBaseDate,
  getLatestPriceDate,
  HoldingsCsvError,
  parseHoldingsCsv,
} from "~/utils/financialAssetCsv";
import type { HoldingsCsv } from "~/utils/financialAssetCsv";

const MAX_FILE_SIZE = 1024 * 1024;

const { t } = useI18n();
const commonStore = useCommonStore();
const financialAssetStore = useFinancialAssetStore();
const { isLoading, withLoading } = useLoadingQueue();
const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
  useInfoDialog();
const {
  showConfirmDialog,
  confirmDialogMessage,
  openConfirmDialog,
  onConfirmYes,
  onConfirmNo,
} = useConfirmDialog();

const fetchSnapshots = async () => {
  await withLoading(async () => {
    try {
      await financialAssetStore.fetchSnapshots();
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    }
  });
};
onMounted(fetchSnapshots);

// ── Import ───────────────────────────────────────────────────────────────────

const target = ref<HoldingsCsv>();
const baseDate = ref<string>();
const fileError = ref<string>();

const clearTarget = () => {
  target.value = undefined;
  commonStore.setHasUnsavedChange(false);
};

const onSelectFile = async (file: File) => {
  fileError.value = undefined;
  if (file.size > MAX_FILE_SIZE) {
    fileError.value = "The file is too large.";
    return;
  }
  try {
    const csv = parseHoldingsCsv(decodeJapaneseText(await file.arrayBuffer()));
    baseDate.value = getDefaultBaseDate(
      new Date(file.lastModified),
      csv.holdings,
    );
    target.value = csv;
    commonStore.setHasUnsavedChange(true);
  } catch (err) {
    if (!(err instanceof HoldingsCsvError)) {
      console.error(err);
    }
    fileError.value =
      err instanceof HoldingsCsvError
        ? err.message
        : "The file could not be read.";
  }
};

const baseDateError = computed(() => {
  if (!baseDate.value) {
    return "Select the date of the holdings.";
  }
  // API は日本時間の今日より後の基準日を受け付けない
  const today = formatToJST(new Date().toISOString())!.slice(0, 10);
  if (baseDate.value > today) {
    return "The base date must not be in the future.";
  }
  const priceDate = getLatestPriceDate(target.value?.holdings ?? []);
  if (baseDate.value < priceDate) {
    return `The base date must not be before the price date in the file (${priceDate}).`;
  }
  return undefined;
});

const onImport = async () => {
  if (!target.value || !baseDate.value || baseDateError.value) {
    return;
  }
  const { account, holdings } = target.value;
  const date = baseDate.value;
  const exists = financialAssetStore.snapshots?.some(
    (s) => s.account === account && s.baseDate === date,
  );
  if (
    exists &&
    !(await openConfirmDialog(
      `${accountLabels[account]} ${date} is already imported. Replace it?`,
    ))
  ) {
    return;
  }
  const result = await withErrorHandling(
    () => financialAssetStore.putSnapshot(account, date, holdings),
    commonStore,
  );
  if (result) {
    clearTarget();
    await openInfoDialog(t("message.info.completeSuccessfully"));
    await fetchSnapshots();
  }
};

// ── History ──────────────────────────────────────────────────────────────────

type HistoryRow = FinancialAssetSnapshot & {
  accountLabel: string;
  importedAt: string;
} & Record<string, unknown>;

const historyRows = computed<HistoryRow[]>(() =>
  (financialAssetStore.snapshots ?? []).map((s) => ({
    ...s,
    accountLabel: accountLabels[s.account],
    importedAt: formatToJST(s.updatedAt) ?? "",
  })),
);

const paginationPageSize = computed(() =>
  historyRows.value.length > 100 ? [100, 300, 500] : undefined,
);

const onDelete = async ({ account, baseDate: date }: HistoryRow) => {
  const confirmed = await openConfirmDialog(
    `Confirm deletion of the import: ${accountLabels[account]} ${date}?`,
  );
  if (!confirmed) {
    return;
  }
  const result = await withErrorHandling(
    () => financialAssetStore.deleteSnapshot(account, date),
    commonStore,
  );
  if (result) {
    await openInfoDialog(t("message.info.completeSuccessfully"));
    await fetchSnapshots();
  }
};

const historyColumnDefs: ColumnDef<HistoryRow>[] = [
  {
    field: "baseDate",
    header: "Base Date",
    sortable: true,
    bodyClass: "text-center",
  },
  {
    field: "accountLabel",
    header: "Account",
    sortable: true,
    bodyClass: "text-center",
  },
  {
    field: "holdingCount",
    header: "Holdings",
    sortable: true,
    bodyClass: "text-center",
  },
  {
    field: "importedAt",
    header: "Imported At",
    sortable: true,
    bodyClass: "text-center",
  },
  {
    header: "Action",
    actionButtons: ["delete"],
    onClickDelete: onDelete,
    headerStyle: { width: "6rem" },
    iconClass: "w-5 h-5 text-indigo-700 translate-y-1",
  },
];
</script>
