<template>
  <Form v-slot="{ meta, handleSubmit, values }">
    <div class="flex justify-end">
      <IconButton
        type="cancel"
        icon-class="w-6 h-6"
        @click:button="() => emit('closeModal')"
      />
    </div>

    <InformationForm
      :item="information"
      :item-defs="itemDefs"
      wrapper-class="flex flex-col items-center mt-4"
      label-class="bg-gray-800 text-white w-1/3 font-cursive"
      item-class="bg-gray-200 w-2/3 !whitespace-normal"
    />

    <Field
      v-slot="{ field, errorMessage }"
      name="price"
      :rules="priceRules"
      :value="security.price"
    >
      <TextBox
        label="Price"
        v-bind="field"
        :error-message="errorMessage"
        required
        type="number"
        wrapper-class="mt-8 w-full items-center"
        label-class="w-20 font-cursive"
        input-wrapper-class="w-40"
        input-class="text-right"
        @blur:event="field.onBlur"
        @input:value="onInput"
      />
    </Field>

    <table class="w-full mt-8 table-fixed">
      <thead>
        <tr class="font-cursive h-8 bg-gray-800 text-white">
          <th class="w-28">Account</th>
          <th class="border-l border-white">Deposit</th>
          <th class="border-l border-white">Quantity</th>
          <th class="border-l border-white">Unit Cost</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(detail, index) in security.details"
          :key="`${detail.account}-${detail.depositType}`"
          class="h-12 border-b border-[#333]"
        >
          <td class="text-center">{{ accountLabels[detail.account] }}</td>
          <td class="px-4 py-2">
            <Field
              v-slot="{ field }"
              :name="`details[${index}].depositType`"
              :value="detail.depositType"
            >
              <SelectBox
                :value="field.value"
                :options="depositTypeOptions"
                select-class="text-center"
                :error-message="
                  isDuplicated(values, index) ? 'Duplicated' : undefined
                "
                @change:value="
                  (value) => {
                    onInput();
                    field?.['onUpdate:modelValue']?.(value);
                  }
                "
              />
            </Field>
          </td>
          <td
            v-for="column in numberColumns"
            :key="column.key"
            class="px-4 py-2"
          >
            <Field
              v-slot="{ field, errorMessage }"
              :name="`details[${index}].${column.key}`"
              :rules="column.rules"
              :value="detail[column.key]"
            >
              <TextBox
                v-bind="field"
                :error-message="errorMessage"
                type="number"
                input-class="text-right"
                @blur:event="field.onBlur"
                @input:value="onInput"
              />
            </Field>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="m-4">
      <Button
        :disabled="!meta.valid || hasDuplicate(values)"
        type="action"
        wrapper-class="flex justify-center mt-8"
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

import type {
  FinancialAssetDepositType,
  FinancialAssetHoldingBase,
} from "~/generated/api/client";
import { schemas } from "~/generated/api/client/schemas";
import Button from "~/components/common/Button.vue";
import IconButton from "~/components/common/IconButton.vue";
import InformationForm from "~/components/common/InformationForm.vue";
import type { ItemDef } from "~/components/common/InformationForm.vue";
import SelectBox from "~/components/common/SelectBox.vue";
import TextBox from "~/components/common/TextBox.vue";
import { useCommonStore } from "~/stores/common";
import {
  accountLabels,
  assetTypeLabels,
  depositTypeLabels,
} from "~/utils/financialAsset";
import type { SecurityHolding } from "~/utils/financialAsset";
import { zodToVeeRules } from "~/utils/zod-to-vee-rules";

const props = defineProps<{
  security: SecurityHolding;
}>();
const emit = defineEmits<{
  (event: "closeModal"): void;
  (event: "submit", value: FinancialAssetHoldingBase): void;
}>();

const commonStore = useCommonStore();
const onInput = () => commonStore.setHasUnsavedChange(true);

const information = computed(() => ({
  code: props.security.code,
  name: props.security.name,
  assetType: assetTypeLabels[props.security.assetType],
}));
const itemDefs: ItemDef[] = [
  { field: "code", label: "Code", skipIfNull: true },
  { field: "name", label: "Name", skipIfNull: true },
  { field: "assetType", label: "Type", skipIfNull: true },
];

const depositTypeOptions = Object.entries(depositTypeLabels).map(
  ([value, label]) => ({ value, label }),
);

const detailShape = schemas.FinancialAssetHoldingDetail.shape;
const priceRules = zodToVeeRules(schemas.FinancialAssetHoldingBase.shape.price);
const numberColumns = [
  {
    key: "quantity" as const,
    rules: [
      ...zodToVeeRules(detailShape.quantity),
      (value: unknown) =>
        Number(value) > 0 || "Please enter a number greater than 0.",
    ],
  },
  { key: "unitCost" as const, rules: zodToVeeRules(detailShape.unitCost) },
];

// 同じ口座に、同じ預り区分の明細は1つだけ
const isDuplicated = (values: GenericObject, index: number) => {
  const { details } = props.security;
  const depositTypeOf = (i: number) =>
    values.details?.[i]?.depositType ?? details[i]?.depositType;
  return details.some(
    ({ account }, i) =>
      i !== index &&
      account === details[index]?.account &&
      depositTypeOf(i) === depositTypeOf(index),
  );
};
const hasDuplicate = (values: GenericObject) =>
  props.security.details.some((_, index) => isDuplicated(values, index));

const onSubmit: SubmissionHandler<GenericObject> = (values) => {
  emit("submit", {
    price: Number(values.price),
    details: props.security.details.map(({ account }, index) => ({
      account,
      depositType: values.details[index]
        .depositType as FinancialAssetDepositType,
      quantity: Number(values.details[index].quantity),
      unitCost: Number(values.details[index].unitCost),
    })),
  });
};
</script>
