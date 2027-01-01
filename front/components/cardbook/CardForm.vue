<template>
  <!-- Enter キーでブラウザ標準の送信が起きないよう、form 要素にしない -->
  <Form v-slot="{ meta, handleSubmit }" as="div">
    <Field
      v-slot="{ field, errorMessage }"
      name="front"
      :rules="validationRules.front"
      :value="card?.front ?? ''"
    >
      <TextBox
        label="Term"
        v-bind="field"
        :error-message="errorMessage"
        required
        wrapper-class="mt-4 w-full justify-center"
        :label-class="mobile ? 'ml-2 font-cursive' : 'w-40 ml-4 font-cursive'"
        :input-wrapper-class="mobile ? 'flex-1 mr-4' : 'w-1/2'"
        @blur:event="field.onBlur"
      />
    </Field>
    <Field
      v-if="!mobile"
      v-slot="{ field, errorMessage }"
      name="back"
      :rules="validationRules.back"
      :value="card?.back ?? ''"
    >
      <TextArea
        label="Description"
        v-bind="field"
        :error-message="errorMessage"
        :rows="4"
        wrapper-class="mt-4 w-full justify-center items-start"
        label-class="w-40 ml-4 font-cursive mt-1"
        input-wrapper-class="w-1/2"
        @blur:event="field.onBlur"
      />
    </Field>
    <slot
      name="button"
      :disabled="!meta.valid"
      :submit="() => handleSubmit(onSubmit)"
    />
  </Form>
</template>

<script setup lang="ts">
import type { GenericObject, SubmissionHandler } from "vee-validate";
import { Form, Field } from "vee-validate";

import TextArea from "~/components/common/TextArea.vue";
import TextBox from "~/components/common/TextBox.vue";
import type { CardbookCardBase } from "~/generated/api/client/api";
import { schemas } from "~/generated/api/client/schemas";
import { zodToVeeRules } from "~/utils/zod-to-vee-rules";

defineProps<{
  /** 編集するカード。追加のときは undefined */
  card?: CardbookCardBase;
  /** モバイルでは用語だけを入力する */
  mobile?: boolean;
}>();

const emit = defineEmits<{
  (event: "submit", card: CardbookCardBase): void;
}>();

const validationRules = {
  front: zodToVeeRules(schemas.CardbookCardBase.shape.front),
  back: zodToVeeRules(schemas.CardbookCardBase.shape.back),
};

const onSubmit: SubmissionHandler<GenericObject> = (values) => {
  emit("submit", {
    front: (values.front as string).trim(),
    back: (values.back as string | undefined)?.trim() || undefined,
  });
};
</script>
