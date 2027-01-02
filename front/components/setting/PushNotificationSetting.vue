<template>
  <div>
    <div class="flex justify-center items-center m-4">
      <span class="w-44 font-cursive">Push Notification</span>
      <div class="w-36 flex justify-center">
        <ToggleSwitch
          label="Push Notification"
          :checked="status === 'on'"
          :disabled="status !== 'on' && status !== 'off'"
          @change:checked="onChange"
        />
      </div>
    </div>
    <p
      :class="[
        'mx-4 text-[0.8rem]',
        status === 'unsupported'
          ? 'text-left text-[#f33]'
          : 'text-center text-[#666]',
      ]"
    >
      {{ note }}
    </p>
  </div>
</template>

<script setup lang="ts">
import ToggleSwitch from "~/components/common/ToggleSwitch.vue";
import {
  usePushNotification,
  type PushNotificationStatus,
} from "~/composables/common/usePushNotification";
import { useCommonStore } from "~/stores/common";
import { withErrorHandling } from "~/utils/api-call";

const commonStore = useCommonStore();
const { getStatus, enable, disable } = usePushNotification();

const status = ref<PushNotificationStatus>();
const note = computed(() => {
  switch (status.value) {
    case undefined:
      return "Preparing...";
    case "unsupported":
      return "Not available in this browser. On iPhone, add this app to the Home Screen and open it from there.";
    case "denied":
      return "Notifications are blocked. Allow them in the settings of the browser or the device.";
    default:
      return "Applies to this device only, immediately.";
  }
});

const refreshStatus = async () => {
  status.value = await getStatus();
};

onMounted(refreshStatus);

const onChange = async (checked: boolean) => {
  await withErrorHandling(() => (checked ? enable() : disable()), commonStore);
  // 許可されなかった場合や失敗した場合も、実際の状態を表示する
  await refreshStatus();
};
</script>
