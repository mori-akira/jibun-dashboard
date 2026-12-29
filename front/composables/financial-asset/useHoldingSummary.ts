import { useHoldingSearch } from "~/composables/financial-asset/useHoldingSearch";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { filterHoldings, sumHoldings } from "~/utils/financialAsset";

/** 絞り込んだ保有の集計と銘柄の選択。通常の保有一覧と共有画面で共有する。 */
export function useHoldingSummary() {
  const financialAssetStore = useFinancialAssetStore();
  const { condition, filtered, securities, ...search } = useHoldingSearch();

  const totals = computed(() => sumHoldings(filtered.value));
  const lastMonthValuation = computed(() => {
    const lastMonth = financialAssetStore.lastMonthHoldings;
    // 先月末までに取込がなければ、比べる対象がない
    return lastMonth?.length
      ? sumHoldings(filterHoldings(lastMonth, condition.value)).valuation
      : undefined;
  });

  const selectedId = ref<string>();
  const selected = computed(() =>
    securities.value.find((s) => s.securityId === selectedId.value),
  );

  return {
    ...search,
    condition,
    filtered,
    securities,
    totals,
    lastMonthValuation,
    selectedId,
    selected,
  };
}
