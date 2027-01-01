import { defineStore } from "pinia";
import { ref } from "vue";

import type { Setting } from "~/generated/api/client/api";
import { useApiClient } from "~/composables/common/useApiClient";

export const useSettingStore = defineStore("setting", () => {
  const setting = ref<Setting | null>(null);
  const { getSettingApi } = useApiClient();

  async function fetchSetting() {
    const res = await getSettingApi().getSettings();
    setting.value = res.data;
  }

  async function putSetting(newSetting: Setting) {
    await getSettingApi().putSettings(newSetting);
  }

  /** 一部の項目だけを変更する。ほかの項目は、別の端末で変更されていても最新の値を保つ。 */
  async function patchSetting(changes: Partial<Setting>) {
    const latest = (await getSettingApi().getSettings()).data;
    await putSetting({ ...latest, ...changes });
  }

  return {
    setting,
    fetchSetting,
    putSetting,
    patchSetting,
  };
});
