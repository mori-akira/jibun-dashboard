<template>
  <div>
    <Breadcrumb :items="[{ text: 'Home', iconName: 'tabler:home' }]" />

    <PanelStack>
      <div class="flex gap-4">
        <Panel title="Salary" icon="tabler:report-money" wrapper-class="w-full">
          <div class="h-36 flex items-center">
            <AnnualComparer
              :selector="
                (salary: Salary) =>
                  salary.overview.grossIncome + salary.overview.bonus
              "
              :value-format="(value: number) => `￥${value.toLocaleString()}`"
              wrapper-class="w-full"
            />
          </div>
        </Panel>
        <Panel
          title="Financial Asset"
          icon="tabler:chart-pie"
          wrapper-class="w-full"
        >
          <div class="h-36 flex justify-center items-center">
            <SummaryFigures
              v-if="asset"
              :valuation="asset.valuationAmount"
              :cost="asset.costAmount"
              hide-last-month
            />
            <p v-else-if="financialAssetStore.transitions">No holdings yet.</p>
          </div>
        </Panel>
      </div>

      <div class="flex gap-4">
        <Panel
          title="Qualification"
          icon="tabler:certificate"
          wrapper-class="w-full items-center"
        >
          <div class="h-36 flex justify-center items-center">
            <RankSummary
              :qualifications="qualificationStore.qualifications ?? []"
              :filter="(q) => q.status === 'acquired'"
              wrapper-class="w-full"
              can-navigate
            />
          </div>
        </Panel>
        <Panel title="Vocabulary" icon="tabler:book" wrapper-class="w-full">
          <div class="h-36 flex items-center">
            <TagCountSummary
              :vocabularies="vocabularyStore.vocabularies ?? []"
              wrapper-class="w-full"
              :on-click-tag="
                (tagId) =>
                  navigateTo({ path: '/vocabulary', query: { tagIds: tagId } })
              "
            />
          </div>
        </Panel>
      </div>
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from "vue";

import type { Salary } from "~/generated/api/client";
import { useCommonStore } from "~/stores/common";
import { useUserStore } from "~/stores/user";
import { useSettingStore } from "~/stores/setting";
import { useSalaryStore } from "~/stores/salary";
import { useFinancialAssetStore } from "~/stores/financialAsset";
import { useQualificationStore } from "~/stores/qualification";
import { useVocabularyStore } from "~/stores/vocabulary";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import AnnualComparer from "~/components/salary/AnnualComparer.vue";
import SummaryFigures from "~/components/financial-asset/SummaryFigures.vue";
import RankSummary from "~/components/qualification/RankSummary.vue";
import TagCountSummary from "~/components/vocabulary/TagCountSummary.vue";
import { withErrorHandling } from "~/utils/api-call";

const commonStore = useCommonStore();
const userStore = useUserStore();
const settingStore = useSettingStore();
const salaryStore = useSalaryStore();
const financialAssetStore = useFinancialAssetStore();
const qualificationStore = useQualificationStore();
const vocabularyStore = useVocabularyStore();

// 最後の月は当月で、現時点の値が入っている
const asset = computed(() => financialAssetStore.transitions?.at(-1));

onMounted(async () => {
  await withErrorHandling(async () => {
    await Promise.all([
      userStore.fetchUser(),
      settingStore.fetchSetting(),
      qualificationStore.fetchQualification(),
      salaryStore.fetchSalary(),
      financialAssetStore.fetchTransitions(),
      vocabularyStore.fetchVocabularies(),
    ]);
  }, commonStore);
});
</script>
