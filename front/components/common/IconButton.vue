<template>
  <button
    type="button"
    :class="['cursor-pointer', wrapperClass]"
    :aria-label="label ?? DEFINITIONS[type].label"
    @click="emit('click:button')"
  >
    <Icon :name="DEFINITIONS[type].icon" :class="iconClass" />
  </button>
</template>

<script setup lang="ts">
const DEFINITIONS = {
  plus: { icon: "tabler:plus", label: "Add" },
  cancel: { icon: "tabler:x", label: "Close" },
  edit: { icon: "tabler:database-edit", label: "Edit" },
  delete: { icon: "tabler:trash", label: "Delete" },
} as const;

defineProps<{
  type: keyof typeof DEFINITIONS;
  /** 読み上げ用の名前。type から決まる既定の名前が用途に合わないときに指定する */
  label?: string;
  wrapperClass?: string;
  iconClass?: string;
}>();

const emit = defineEmits<{
  (event: "click:button"): void;
}>();
</script>
