<template>
  <div>
    <!-- 金額と比率は下の一覧にあるので、棒は読み上げの対象にしない -->
    <div class="flex h-5 gap-[2px] rounded overflow-hidden" aria-hidden="true">
      <div
        v-for="item in items"
        :key="item.key"
        :title="`${item.label}: ${formatYen(item.valuation)} (${formatRate(item.share)})`"
        :style="{
          backgroundColor: item.color,
          flexGrow: item.valuation,
          flexBasis: 0,
        }"
      ></div>
    </div>
    <table class="w-full mt-4">
      <thead class="sr-only">
        <tr>
          <th>Name</th>
          <th>Valuation</th>
          <th>Share</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="item in items"
          :key="item.key"
          class="border-b border-[#ddd] last:border-0"
        >
          <td class="py-2">
            <span
              class="inline-block w-3 h-3 rounded-[2px] mr-2"
              :style="{ backgroundColor: item.color }"
            ></span>
            {{ item.label }}
          </td>
          <td class="py-2 text-right">{{ formatYen(item.valuation) }}</td>
          <td class="py-2 w-20 text-right font-bold">
            {{ formatRate(item.share) }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { formatRate, formatYen } from "~/utils/financialAsset";
import type { CompositionItem } from "~/utils/financialAsset";

defineProps<{ items: CompositionItem[] }>();
</script>
