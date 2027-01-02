<template>
  <!-- 外側の余白は持たない。配置は PanelStack など親側で決める -->
  <div
    :class="['p-4 rounded-lg bg-white shadow-[2px_2px_4px_#000]', wrapperClass]"
  >
    <div v-if="title" class="flex justify-between items-start">
      <h3>
        <Icon v-if="icon" :name="icon" class="adjust-icon-4" />
        <span class="font-cursive font-bold ml-2">{{ title }}</span>
      </h3>
      <slot name="action" />
    </div>
    <slot />
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title?: string;
  icon?: string;
  wrapperClass?: string;
}>();

defineSlots<{
  default(): unknown;
  /** 見出しの右端に置くボタンなど。title を指定したときだけ表示する */
  action?(): unknown;
}>();
</script>
