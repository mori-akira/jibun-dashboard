import { useI18n } from "vue-i18n";

import type { FinancialAssetPriceTaskStatus } from "~/generated/api/client";
import { useInfoDialog } from "~/composables/common/useDialog";
import { usePolling } from "~/composables/common/usePolling";
import { useHoldingSearch } from "~/composables/financial-asset/useHoldingSearch";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { getErrorMessage } from "~/utils/error";
import { filterHoldings, sumHoldings } from "~/utils/financialAsset";

/** 保有一覧の集計と価格の更新。PC とモバイルの画面で共有する。 */
export function useHoldings() {
  const { t } = useI18n();
  const commonStore = useCommonStore();
  const financialAssetStore = useFinancialAssetStore();
  const {
    isLoading,
    fetchWithLoading,
    selectors,
    condition,
    onClickOption,
    filtered,
    securities,
  } = useHoldingSearch();
  const { showInfoDialog, infoDialogMessage, openInfoDialog, onInfoOk } =
    useInfoDialog();

  const fetchHoldings = () =>
    Promise.all([
      fetchWithLoading(financialAssetStore.fetchHoldings),
      fetchWithLoading(financialAssetStore.fetchLastMonthHoldings),
    ]);
  onMounted(fetchHoldings);

  const totals = computed(() => sumHoldings(filtered.value));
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
