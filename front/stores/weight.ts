import { defineStore } from "pinia";
import { ref } from "vue";

import type { Weight } from "~/generated/api/client/api";
import { useApiClient } from "~/composables/common/useApiClient";

export const useWeightStore = defineStore("weight", () => {
  const weights = ref<Weight[] | null>(null);
  const { getWeightApi } = useApiClient();

  async function fetchWeights() {
    const res = await getWeightApi().getWeights();
    weights.value = res.data;
  }

  /** 体重を記録する。同じ日の記録は上書きする。 */
  async function putWeight(targetDate: string, weight: number) {
    await getWeightApi().putWeights(targetDate, { weight });
  }

  async function deleteWeight(targetDate: string) {
    await getWeightApi().deleteWeights(targetDate);
  }

  return { weights, fetchWeights, putWeight, deleteWeight };
});
