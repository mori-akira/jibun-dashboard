<template>
  <div class="m-4">
    <div class="flex justify-center">
      <span class="w-44 font-cursive">Reminder Times</span>
      <div class="w-36">
        <div
          v-for="(time, index) in modelValue"
          :key="index"
          class="flex items-center mb-3"
        >
          <input
            type="time"
            :value="time"
            :aria-label="`Reminder Time ${index + 1}`"
            :aria-invalid="!!errorMessage"
            :class="[
              'w-28 text-center outline-none border-b-2 transition duration-200',
              errorMessage
                ? 'border-[#f33]'
                : 'border-[#aaa] focus:border-[#333] focus:bg-indigo-50',
            ]"
            @input="onInput(index, $event)"
          />
          <button
            type="button"
            :aria-label="`Delete Reminder Time ${index + 1}`"
            class="ml-4 hover:cursor-pointer"
            @click="onDelete(index)"
          >
            <Icon name="tabler:trash" class="adjust-icon-4" />
          </button>
        </div>
        <Button
          size="small"
          type="add"
          :disabled="modelValue.length >= MAX_REMINDER_TIMES"
          @click:button="onAdd"
        >
          <Icon name="tabler:plus" class="adjust-icon-4" />
          <span class="ml-1">Add</span>
        </Button>
      </div>
    </div>
    <p v-if="errorMessage" class="mt-2 text-center text-[0.8rem] text-[#f33]">
      {{ errorMessage }}
    </p>
    <p class="mt-2 text-center text-[0.8rem] text-[#666]">
      Notifies you at these times (JST) if the day's weight is not recorded. Up
      to {{ MAX_REMINDER_TIMES }} times.
    </p>
  </div>
</template>

<script setup lang="ts">
import Button from "~/components/common/Button.vue";
import { getNextReminderTime, MAX_REMINDER_TIMES } from "~/utils/reminderTimes";

const props = defineProps<{
  modelValue: string[];
  errorMessage?: string;
}>();

const emit = defineEmits<{
  (event: "update:modelValue", value: string[]): void;
}>();

const onInput = (index: number, e: Event) => {
  const { value } = e.target as HTMLInputElement;
  emit("update:modelValue", props.modelValue.with(index, value));
};
const onDelete = (index: number) => {
  emit("update:modelValue", props.modelValue.toSpliced(index, 1));
};
const onAdd = () => {
  emit("update:modelValue", [
    ...props.modelValue,
    getNextReminderTime(props.modelValue),
  ]);
};
</script>
