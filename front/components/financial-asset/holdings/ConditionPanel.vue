<template>
  <Panel title="Condition" icon="tabler:search">
    <TextBox
      v-model="keyword"
      label="Keyword"
      wrapper-class="m-4 items-center"
      label-class="w-25 font-cursive"
      input-wrapper-class="w-[28rem]"
    />
    <MultiOptionSelector
      v-for="selector in selectors"
      :key="selector.key"
      :label="selector.label"
      :options="Object.values(selector.labels)"
      :values="Object.keys(selector.labels)"
      :selected-options="condition[selector.key]"
      wrapper-class="m-4 flex justify-start items-center gap-4"
      label-class="w-25 font-cursive"
      @click:value="(value) => emit('click:option', selector.key, value)"
    />
  </Panel>
</template>

<script setup lang="ts">
import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import Panel from "~/components/common/Panel.vue";
import TextBox from "~/components/common/TextBox.vue";
import type {
  HoldingCondition,
  HoldingSelector,
  HoldingSelectorKey,
} from "~/utils/financialAsset";

defineProps<{
  condition: HoldingCondition;
  selectors: HoldingSelector[];
}>();
const keyword = defineModel<string>("keyword", { required: true });

const emit = defineEmits<{
  (event: "click:option", key: HoldingSelectorKey, value: string): void;
}>();
</script>
