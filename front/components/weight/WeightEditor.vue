<template>
  <Form v-slot="{ meta, handleSubmit }">
    <div class="flex justify-end">
      <IconButton
        type="cancel"
        icon-class="w-6 h-6"
        @click:button="emit('closeModal')"
      />
    </div>
    <p class="text-center text-lg font-bold">{{ title }}</p>

    <Field
      v-slot="{ field, errorMessage }"
      name="weight"
      :rules="weightRules"
      :value="weight ?? ''"
    >
      <TextBox
        ref="weightInput"
        label="Weight (kg)"
        v-bind="field"
        :error-message="errorMessage"
        required
        type="number"
        wrapper-class="mt-6 w-full justify-center"
        label-class="w-28 font-cursive"
        input-wrapper-class="w-36"
        input-class="text-right"
        @blur:event="field.onBlur"
        @input:value="() => commonStore.setHasUnsavedChange(true)"
        @keydown:enter="handleSubmit(onSubmit)"
      />
    </Field>

    <div class="flex justify-center gap-8 mt-8 mb-2">
      <Button
        v-if="weight !== undefined"
        type="delete"
        @click:button="emit('delete')"
      >
        <Icon name="tabler:trash" class="adjust-icon-4" />
        <span class="ml-2">Delete</span>
      </Button>
      <Button
        :disabled="!meta.valid"
        type="action"
        @click:button="handleSubmit(onSubmit)"
      >
        <Icon name="tabler:database-share" class="adjust-icon-4" />
        <span class="ml-2">Execute</span>
      </Button>
    </div>
  </Form>
</template>

<script setup lang="ts">
import type { GenericObject, SubmissionHandler } from "vee-validate";
import { Form, Field } from "vee-validate";

import Button from "~/components/common/Button.vue";
import IconButton from "~/components/common/IconButton.vue";
import TextBox from "~/components/common/TextBox.vue";
import type { TextBoxExpose } from "~/components/common/TextBox.vue";
import { schemas } from "~/generated/api/client/schemas";
import { useCommonStore } from "~/stores/common";
import { zodToVeeRules } from "~/utils/zod-to-vee-rules";

defineProps<{
  /** 入力の対象（対象年月日、または目標） */
  title: string;
  /** 登録済みの体重。未登録なら undefined */
  weight?: number;
}>();

const emit = defineEmits<{
  (event: "closeModal" | "delete"): void;
  (event: "submit", weight: number): void;
}>();

const commonStore = useCommonStore();

const weightSchema = schemas.WeightBase.shape.weight;
const weightRules = [
  ...zodToVeeRules(weightSchema),
  (value: unknown) =>
    weightSchema.safeParse(Number(value)).success ||
    "Please enter up to one decimal place.",
];

const weightInput = ref<TextBoxExpose>();
onMounted(() => weightInput.value?.focus());

const onSubmit: SubmissionHandler<GenericObject> = (values) => {
  emit("submit", Number(values.weight));
};
</script>
