import { defineStore } from "pinia";
import { ref } from "vue";

import type {
  FinancialAssetAccount,
  FinancialAssetHolding,
  FinancialAssetHoldingBase,
  FinancialAssetSnapshot,
  FinancialAssetSnapshotHolding,
  FinancialAssetTransition,
  FinancialAssetType,
} from "~/generated/api/client/api";
import { useApiClient } from "~/composables/common/useApiClient";
import { getLastMonthEnd, getTodayJST } from "~/utils/date";

export const useFinancialAssetStore = defineStore("financialAsset", () => {
  const holdings = ref<FinancialAssetHolding[] | null>(null);
  const lastMonthHoldings = ref<FinancialAssetHolding[] | null>(null);
  const transitions = ref<FinancialAssetTransition[] | null>(null);
  const snapshots = ref<FinancialAssetSnapshot[] | null>(null);
  const { getFinancialAssetApi } = useApiClient();

  async function fetchHoldings() {
    const res = await getFinancialAssetApi().getFinancialAssetHoldings();
    holdings.value = res.data;
  }

  /** 先月末の時点の保有と評価額を取得する。 */
  async function fetchLastMonthHoldings() {
    const res = await getFinancialAssetApi().getFinancialAssetHoldings(
      getLastMonthEnd(getTodayJST()),
    );
    lastMonthHoldings.value = res.data;
  }

  async function fetchTransitions() {
    const res = await getFinancialAssetApi().getFinancialAssetTransitions();
    transitions.value = res.data;
  }

  /** 銘柄の保有明細と現在価格を更新する。 */
  async function putHolding(
    securityId: string,
    holding: FinancialAssetHoldingBase,
  ) {
    await getFinancialAssetApi().putFinancialAssetHoldingsById(
      securityId,
      holding,
    );
  }

  async function putSecurity(
    securityId: string,
    assetType: FinancialAssetType,
  ) {
    await getFinancialAssetApi().putFinancialAssetSecuritiesById(securityId, {
      assetType,
    });
  }

  /** 価格の更新を依頼し、タスクの ID を返す。 */
  async function postPriceTask() {
    const res = await getFinancialAssetApi().postFinancialAssetPriceTasks();
    return res.data.taskId;
  }

  async function fetchPriceTaskStatus(taskId: string) {
    const res =
      await getFinancialAssetApi().getFinancialAssetPriceTasksById(taskId);
    return res.data.status;
  }

  async function fetchSnapshots() {
    const res = await getFinancialAssetApi().getFinancialAssetSnapshots();
    snapshots.value = res.data;
  }

  async function putSnapshot(
    account: FinancialAssetAccount,
    baseDate: string,
    snapshotHoldings: FinancialAssetSnapshotHolding[],
  ) {
    await getFinancialAssetApi().putFinancialAssetSnapshots(account, baseDate, {
      holdings: snapshotHoldings,
    });
  }

  async function deleteSnapshot(
    account: FinancialAssetAccount,
    baseDate: string,
  ) {
    await getFinancialAssetApi().deleteFinancialAssetSnapshots(
      account,
      baseDate,
    );
  }

  return {
    holdings,
    lastMonthHoldings,
    transitions,
    snapshots,
    fetchHoldings,
    fetchLastMonthHoldings,
    fetchTransitions,
    putHolding,
    putSecurity,
    postPriceTask,
    fetchPriceTaskStatus,
    fetchSnapshots,
    putSnapshot,
    deleteSnapshot,
  };
});
