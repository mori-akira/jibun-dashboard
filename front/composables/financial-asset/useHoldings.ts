import { useI18n } from "vue-i18n";

import type { FinancialAssetPriceTaskStatus } from "~/generated/api/client";
import { useInfoDialog } from "~/composables/common/useDialog";
import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { usePolling } from "~/composables/common/usePolling";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { getErrorMessage } from "~/utils/error";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
  filterHoldings,
  groupBySecurity,
  sumHoldings,
} from "~/utils/financialAsset";
import type { HoldingCondition } from "~/utils/financialAsset";

/** 保有一覧の絞り込み・集計・価格の更新。PC とモバイルの画面で共有する。 */
export function useHoldings() {
  const { t } = useI18n();
  const commonStore = useCommonStore();
  const financialAssetStore = useFinancialAssetStore();
  const { isLoading, withLoading } = useLoadingQueue();
  const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
    useInfoDialog();

  const fetchWithLoading = async (fetch: () => Promise<void>) => {
    await withLoading(async () => {
      try {
        await fetch();
      } catch (err) {
        console.error(err);
        commonStore.addErrorMessage(getErrorMessage(err));
      }
    });
  };
  const fetchHoldings = () =>
    Promise.all([
      fetchWithLoading(financialAssetStore.fetchHoldings),
      fetchWithLoading(financialAssetStore.fetchLastMonthHoldings),
    ]);
  onMounted(fetchHoldings);

  // ── Condition ────────────────────────────────────────────────────────────────

  type SelectorKey = Exclude<keyof HoldingCondition, "keyword">;
  const selectors: {
    key: SelectorKey;
    label: string;
    labels: Record<string, string>;
  }[] = [
    { key: "accounts", label: "Account", labels: accountLabels },
    { key: "assetTypes", label: "Type", labels: assetTypeLabels },
    { key: "depositTypes", label: "Deposit", labels: depositTypeLabels },
  ];
  const condition = ref<HoldingCondition>({
    keyword: "",
    accounts: [],
    assetTypes: [],
    depositTypes: [],
  });
  const onClickOption = (key: SelectorKey, value: string) => {
    const selected = condition.value[key];
    condition.value[key] = selected.includes(value)
      ? selected.filter((e) => e !== value)
      : [...selected, value];
  };

  const filtered = computed(() =>
    filterHoldings(financialAssetStore.holdings ?? [], condition.value),
  );
  const totals = computed(() => sumHoldings(filtered.value));
  const securities = computed(() => groupBySecurity(filtered.value));
  const lastMonthValuation = computed(() => {
    const lastMonth = financialAssetStore.lastMonthHoldings;
    // 先月末までに取込がなければ、比べる対象がない
    return lastMonth?.length
      ? sumHoldings(filterHoldings(lastMonth, condition.value)).valuation
      : undefined;
  });

  // ── Detail ───────────────────────────────────────────────────────────────────

  const selectedId = ref<string>();
  const selected = computed(() =>
    securities.value.find((s) => s.securityId === selectedId.value),
  );

  // ── Price update ─────────────────────────────────────────────────────────────

  const isRequesting = ref(false);
  const taskId = ref<string>();
  const { isActive: isPolling, start: startPolling } =
    usePolling<FinancialAssetPriceTaskStatus>({
      intervalMs: 2000,
      timeoutMs: 2 * 60 * 1000,
      async onPoll() {
        try {
          return await financialAssetStore.fetchPriceTaskStatus(taskId.value!);
        } catch (err) {
          console.error(err);
          commonStore.addErrorMessage(getErrorMessage(err));
          throw err;
        }
      },
      async shouldStop({ result }) {
        if (result === "FAILED") {
          commonStore.addErrorMessage("Failed to update the prices.");
        } else if (result === "COMPLETED") {
          await fetchHoldings();
          // ダイアログを閉じるまで待つと、更新中の表示が残る
          void openInfoDialog(t("message.info.completeSuccessfully"));
        }
        return result === "COMPLETED" || result === "FAILED";
      },
      onTimeout: () => {
        commonStore.addErrorMessage(t("message.error.timeout"));
      },
    });
  const isUpdatingPrices = computed(
    () => isRequesting.value || isPolling.value,
  );

  const onUpdatePrices = async () => {
    isRequesting.value = true;
    try {
      taskId.value = await financialAssetStore.postPriceTask();
      await startPolling();
    } catch (err) {
      console.error(err);
      commonStore.addErrorMessage(getErrorMessage(err));
    } finally {
      isRequesting.value = false;
    }
  };

  return {
    isLoading,
    selectors,
    condition,
    onClickOption,
    totals,
    securities,
    lastMonthValuation,
    selectedId,
    selected,
    isUpdatingPrices,
    onUpdatePrices,
    showInfoDialog,
    infoDialogMessage,
    onInfoOk,
  };
}
