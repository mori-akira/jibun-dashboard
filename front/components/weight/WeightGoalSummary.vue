<template>
  <div
    :class="['flex items-center', mobile ? 'justify-between gap-4 pl-4' : 'px-4 gap-12']"
  >
    <span v-if="goal === null">Not set</span>
    <div
      v-else
      :class="['flex', mobile ? 'flex-col gap-y-1' : 'items-center gap-x-6']"
    >
      <span class="text-xl font-bold">{{ formatWeight(goal) }} kg</span>
      <span
        v-if="latest !== undefined"
        :class="['text-[#666]', mobile ? 'text-sm' : 'text-base']"
      >
        Current {{ formatWeight(latest) }} kg
        <span :class="diffClass">({{ diff }} kg)</span>
      </span>
    </div>
    <Button
      size="small"
      type="action"
      wrapper-class="shrink-0 whitespace-nowrap"
      :button-class="mobile ? '' : 'w-32'"
      @click:button="emit('click:edit')"
    >
      <Icon name="tabler:database-edit" class="text-base translate-y-0.5" />
      <span class="font-cursive ml-2">Edit</span>
      <span class="sr-only">Goal</span>
    </Button>
  </div>
</template>

<script setup lang="ts">
import Button from "~/components/common/Button.vue";
import { formatWeight, formatWeightDiff } from "~/utils/weight";

const props = defineProps<{
  /** 目標体重。未設定なら null */
  goal: number | null;
  /** 最新の記録。記録がなければ undefined */
  latest?: number;
  /** 幅が狭い画面向けに、目標と記録を縦に並べ、文字とボタンを小さくする */
  mobile?: boolean;
}>();

const emit = defineEmits<{
  (event: "click:edit"): void;
}>();

/** 最新の記録と目標の差 */
const diff = computed(() =>
  formatWeightDiff((props.latest ?? 0) - (props.goal ?? 0)),
);
// 色は、カレンダーの体重の増減と揃える
const diffClass = computed(() => {
  if (diff.value.startsWith("+")) return "text-red-700";
  return diff.value.startsWith("-") ? "text-blue-700" : "";
});
</script>
