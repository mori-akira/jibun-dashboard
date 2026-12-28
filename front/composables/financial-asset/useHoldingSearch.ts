import { useLoadingQueue } from "~/composables/common/useLoadingQueue";
import { useCommonStore } from "~/stores/common";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { getErrorMessage } from "~/utils/error";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
  filterHoldings,
  groupBySecurity,
} from "~/utils/financialAsset";
import type {
  HoldingCondition,
  HoldingSelector,
  HoldingSelectorKey,
} from "~/utils/financialAsset";

/** 取得済みの保有を条件で絞り込む。保有一覧と編集の画面で共有する。 */
export function useHoldingSearch() {
  const commonStore = useCommonStore();
  const financialAssetStore = useFinancialAssetStore();
  const { isLoading, withLoading } = useLoadingQueue();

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
  const selectors: HoldingSelector[] = [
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
  const onClickOption = (key: HoldingSelectorKey, value: string) => {
    const selected = condition.value[key];
    condition.value[key] = selected.includes(value)
      ? selected.filter((e) => e !== value)
      : [...selected, value];
  };

  const filtered = computed(() =>
    filterHoldings(financialAssetStore.holdings ?? [], condition.value),
  );
  const securities = computed(() => groupBySecurity(filtered.value));

  return {
    isLoading,
    fetchWithLoading,
    selectors,
    condition,
    onClickOption,
    filtered,
    securities,
  };
}
