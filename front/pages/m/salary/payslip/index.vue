<template>
  <div>
    <Breadcrumb
      :items="[
        { text: 'Salary', iconName: 'tabler:report-money', link: '/m/salary' },
        { text: 'Payslip', iconName: 'tabler:align-box-left-top' },
      ]"
    />

    <PanelStack mobile>
      <Panel>
        <SelectBox
          v-model="targetFinancialYear"
          label="Financial Year"
          :options="
            financialYears
              .map((year) => ({
                label: year,
                value: year,
              }))
              .toReversed()
          "
          wrapper-class="items-center"
          label-class="font-cursive"
        />
      </Panel>

      <Panel wrapper-class="h-[calc(100vh-13rem)] overflow-y-auto">
        <Payslip
          v-for="salary in filterSalaryByFinancialYear(
            salaryStore.salaries ?? [],
            targetFinancialYear,
            financialYearStartMonth,
          )"
          :key="salary.salaryId"
          :salary="salary"
          wrapper-class="min-w-72 h-[calc(100vh-16rem)] overflow-y-auto"
          title-class="font-cursive font-bold"
          headline-class="font-cursive"
          label-class="font-cursive"
        />
      </Panel>
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import SelectBox from "~/components/common/SelectBox.vue";
import Payslip from "~/components/salary/Payslip.vue";

import { useCommonStore } from "~/stores/common";
import { useSettingStore } from "~/stores/setting";
import { useSalaryStore } from "~/stores/salary";

definePageMeta({
  layout: "mobile",
});

const commonStore = useCommonStore();
const settingStore = useSettingStore();
const salaryStore = useSalaryStore();

onMounted(async () => {
  await fetchSalary();
});

const financialYearStartMonth = computed(
  () => settingStore.setting?.salary.financialYearStartMonth ?? 1,
);

const fetchSalary = async () => {
  await withErrorHandling(
    async () => await salaryStore.fetchSalary(undefined),
    commonStore,
  );
};

const financialYears = computed(() =>
  getFinancialYears(salaryStore.salaries ?? [], financialYearStartMonth.value),
);
const targetFinancialYear = ref("");
watch(
  () => financialYears.value,
  () => (targetFinancialYear.value = financialYears.value.at(-1) ?? ""),
  { immediate: true },
);
</script>
