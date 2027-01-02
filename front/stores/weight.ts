import { defineStore } from "pinia";
import { ref } from "vue";

import type { Weight } from "~/generated/api/client/api";
import { useApiClient } from "~/composables/common/useApiClient";

export const useWeightStore = defineStore("weight", () => {
  const weights = ref<Weight[] | null>(null);
  /** 目標体重。未取得なら undefined、未設定なら null */
  const goal = ref<number | null>();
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

  async function fetchGoal() {
    const res = await getWeightApi().getWeightGoals();
    goal.value = res.data.weight ?? null;
  }

  async function putGoal(weight: number) {
    await getWeightApi().putWeightGoals({ weight });
  }

  async function deleteGoal() {
    await getWeightApi().deleteWeightGoals();
  }

  return {
    weights,
    goal,
    fetchWeights,
    putWeight,
    deleteWeight,
    fetchGoal,
    putGoal,
    deleteGoal,
  };
});
