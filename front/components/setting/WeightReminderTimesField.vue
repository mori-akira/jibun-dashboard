<template>
  <Field
    :key="`reminderTimes-${reminderTimes.join()}`"
    v-slot="{ value, handleChange, errorMessage }"
    name="weight.reminderTimes"
    :rules="(value: unknown) => validateReminderTimes(value as string[])"
    :value="reminderTimes"
  >
    <WeightReminderTimes
      :model-value="value ?? []"
      :error-message="errorMessage"
      @update:model-value="
        (times) => {
          handleChange(times);
          commonStore.setHasUnsavedChange(true);
        }
      "
    />
  </Field>
</template>

<script setup lang="ts">
import { Field } from "vee-validate";

import WeightReminderTimes from "~/components/setting/WeightReminderTimes.vue";
import { useCommonStore } from "~/stores/common";
import { useSettingStore } from "~/stores/setting";
import { validateReminderTimes } from "~/utils/reminderTimes";

const commonStore = useCommonStore();
const settingStore = useSettingStore();
const reminderTimes = computed(
  () => settingStore.setting?.weight?.reminderTimes ?? [],
);
</script>
