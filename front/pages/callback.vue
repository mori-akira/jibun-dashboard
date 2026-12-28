<template>
  <div class="text-center p-4">
    <p class="font-bold text-lg">Logging in...</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useCommonStore } from "~/stores/common";
import { useAuth } from "~/composables/common/useAuth";

const commonStore = useCommonStore();
const { handleCallback } = useAuth();

// トップへ戻る場合のみ、モバイル端末ならモバイル用のトップへ振り分ける
const resolveReturnPath = (returnPath: string): string => {
  const isMobile = /iPhone|iPod|Android.+Mobile/i.test(navigator.userAgent);
  return returnPath === "/" && isMobile ? "/m" : returnPath;
};

onMounted(async () => {
  if (!import.meta.client) {
    return;
  }
  try {
    const returnPath = await handleCallback();
    await navigateTo(resolveReturnPath(returnPath || "/"));
  } catch (err) {
    commonStore.addErrorMessage("Failed to login. Please try again.");
    console.warn("Login failed:", err);
    await navigateTo("/");
  }
});
</script>
