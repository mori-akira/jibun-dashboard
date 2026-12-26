import { defineStore } from "pinia";
import { ref } from "vue";

import type {
  FinancialAssetAccount,
  FinancialAssetSnapshot,
  FinancialAssetSnapshotHolding,
} from "~/generated/api/client/api";
import { useApiClient } from "~/composables/common/useApiClient";

export const useFinancialAssetStore = defineStore("financialAsset", () => {
  const snapshots = ref<FinancialAssetSnapshot[] | null>(null);
  const { getFinancialAssetApi } = useApiClient();

  async function fetchSnapshots() {
    const res = await getFinancialAssetApi().getFinancialAssetSnapshots();
    snapshots.value = res.data;
  }

  async function putSnapshot(
    account: FinancialAssetAccount,
    baseDate: string,
    holdings: FinancialAssetSnapshotHolding[],
  ) {
    await getFinancialAssetApi().putFinancialAssetSnapshots(account, baseDate, {
      holdings,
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

  return { snapshots, fetchSnapshots, putSnapshot, deleteSnapshot };
});
