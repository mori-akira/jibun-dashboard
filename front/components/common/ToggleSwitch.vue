<template>
  <button
    type="button"
    role="switch"
    :aria-checked="checked"
    :aria-label="label"
    :disabled="disabled"
    :class="[
      'relative inline-block shrink-0 w-12 h-6 rounded-full transition duration-200',
      checked ? 'bg-[#88f]' : 'bg-[#aaa]',
      disabled ? 'opacity-50' : 'hover:cursor-pointer',
    ]"
    @click="emit('change:checked', !checked)"
  >
    <span
      :class="[
        'absolute top-0.5 left-0.5 w-5 h-5 rounded-full bg-white shadow transition duration-200',
        { 'translate-x-6': checked },
      ]"
    />
  </button>
</template>

<script setup lang="ts">
defineProps<{
  checked: boolean;
  label: string;
  disabled?: boolean;
}>();

const emit = defineEmits<{
  (event: "change:checked", value: boolean): void;
}>();
</script>
