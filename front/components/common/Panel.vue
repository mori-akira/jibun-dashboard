<template>
  <!-- 外側の余白は持たない。配置は PanelStack など親側で決める -->
  <div
    :class="['p-4 rounded-lg bg-white shadow-[2px_2px_4px_#000]', wrapperClass]"
  >
    <slot />
  </div>
</template>

<script setup lang="ts">
defineProps<{
  wrapperClass?: string;
}>();
</script>
