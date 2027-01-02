<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[{ text: 'Salary', iconName: 'tabler:report-money' }]"
      />
      <div class="flex items-center mr-4">
        <Button
          type="navigation"
          size="small"
          html-type="button"
          button-class="w-32"
          @click:button="() => navigateTo('/salary/payslip')"
        >
          <Icon
            name="tabler:align-box-left-top"
            class="text-base translate-y-0.5"
          />
          <span class="font-cursive ml-2">Payslip</span>
        </Button>
        <Button
          type="navigation"
          size="small"
          html-type="button"
          button-class="w-32"
          wrapper-class="ml-2"
          @click:button="() => navigateTo('/salary/edit')"
        >
          <Icon name="tabler:database-edit" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Edit</span>
        </Button>
      </div>
    </div>

    <PanelStack>
      <Panel>
        <SelectBox
          v-model="baseFinancialYear"
          label="Base Financial Year"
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

      <div class="flex gap-4">
        <Panel wrapper-class="w-5/12">
          <h3>
            <Icon name="tabler:coin-yen" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Annual Income</span>
          </h3>
          <div class="h-36 flex items-center">
            <AnnualComparer
              :selector="(salary: Salary) => salary.overview.grossIncome + salary.overview.bonus"
              :value-format="(value: number) => `￥${value.toLocaleString()}`"
              :base-financial-year="baseFinancialYear"
              :financial-year-start-month="financialYearStartMonth"
              wrapper-class="w-full"
            />
          </div>
        </Panel>
        <Panel wrapper-class="w-7/12">
          <h3>
            <Icon name="tabler:graph" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Transition</span>
          </h3>
          <div class="h-36 flex items-center">
            <TransitionGraph
              :labels="
                trimArray(targetFinancialYears, transitionItemCount, {
                  from: 'end',
                })
              "
              :values="
                trimArray(annualIncomes, transitionItemCount, { from: 'end' })
              "
              :y-axis-min="0"
              :show-y-grid="true"
              wrapper-class="w-full h-36 mt-4"
            />
          </div>
        </Panel>
      </div>

      <div class="flex gap-4">
        <Panel wrapper-class="w-5/12">
          <h3>
            <Icon name="tabler:stopwatch" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Annual Overtime</span>
          </h3>
          <div class="h-36 flex items-center">
            <AnnualComparer
              :selector="(salary: Salary) => salary.overview.overtime"
              :value-format="(value: number) => `${value.toLocaleString()} H`"
              :base-financial-year="baseFinancialYear"
              :financial-year-start-month="financialYearStartMonth"
              positive-color-text-class="text-red-600"
              negative-color-text-class="text-blue-600"
              positive-color-background-class="bg-red-600"
              negative-color-background-class="bg-blue-600"
              wrapper-class="w-full"
            />
          </div>
        </Panel>
        <Panel wrapper-class="w-7/12">
          <h3>
            <Icon name="tabler:graph" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Transition</span>
          </h3>
          <div class="h-36 flex items-center">
            <TransitionGraph
              :labels="
                trimArray(targetFinancialYears, transitionItemCount, {
                  from: 'end',
                })
              "
              :values="
                trimArray(annualOvertime, transitionItemCount, { from: 'end' })
              "
              :y-axis-min="0"
              :show-y-grid="true"
              wrapper-class="w-full h-36 mt-4"
            />
          </div>
        </Panel>
      </div>

      <div class="flex gap-4">
        <Panel wrapper-class="w-9/12 min-w-0">
          <h3>
            <Icon name="tabler:clipboard-data" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Compare</span>
          </h3>
          <Tabs
            :tabs="[
              { label: 'Gross Income', slot: 'grossIncome' },
              { label: 'Net Income', slot: 'netIncome' },
              { label: 'Operating Time', slot: 'operatingTime' },
              { label: 'Overtime', slot: 'overtime' },
              { label: 'Bonus', slot: 'bonus' },
            ]"
            :init-tab="selectedTab"
            button-class="font-cursive whitespace-nowrap"
            tab-list-wrapper-class="overflow-x-auto"
            @change:tab="onChangeTab"
          >
            <template #grossIncome>
              <div class="mt-4">
                <OverviewCompareGraph
                  :datasets="compareData.grossIncome"
                  :y-axis-max="incomeMaxRange"
                />
              </div>
            </template>
            <template #netIncome>
              <div class="mt-4">
                <OverviewCompareGraph
                  :datasets="compareData.netIncome"
                  :y-axis-max="incomeMaxRange"
                />
              </div>
            </template>
            <template #operatingTime>
              <div class="mt-4">
                <OverviewCompareGraph :datasets="compareData.operatingTime" />
              </div>
            </template>
            <template #overtime>
              <div class="mt-4">
                <OverviewCompareGraph :datasets="compareData.overtime" />
              </div>
            </template>
            <template #bonus>
              <div class="mt-4">
                <OverviewCompareGraph :datasets="compareData.bonus" />
              </div>
            </template>
          </Tabs>
        </Panel>
        <Panel wrapper-class="w-3/12 min-w-0">
          <OverviewCompareSummary :summary-data="summaryData" />
        </Panel>
      </div>

      <div class="flex gap-4">
        <Panel wrapper-class="w-9/12 min-w-0">
          <h3>
            <Icon name="tabler:chart-bar" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Composition</span>
          </h3>
          <div class="mt-4">
            <StructureCompositionGraph
              :summary="structureSummary"
              :base-financial-year="baseFinancialYear"
              :financial-year-start-month="financialYearStartMonth"
              :selected-month-index="selectedStructureMonth"
              wrapper-class="w-full h-48"
              @click:month="onClickStructureMonth"
            />
          </div>
        </Panel>
        <Panel wrapper-class="w-3/12 min-w-0">
          <StructureCompositionSummary
            :summary="structureSummary"
            :base-financial-year="baseFinancialYear"
            :financial-year-start-month="financialYearStartMonth"
            :selected-month-index="selectedStructureMonth"
          />
        </Panel>
      </div>

      <Panel wrapper-class="overflow-x-auto">
        <h3>
          <Icon name="tabler:align-box-left-top" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Payslip</span>
        </h3>
        <div class="h-128 flex justify-between items-center px-4 py-2">
          <template
            v-for="(salary, i) in padArray(
              trimArray(
                filterSalaryByFinancialYears(
                  salaryStore.salaries ?? [],
                  targetFinancialYears,
                  financialYearStartMonth,
                ).toReversed(),
                3,
              ),
              3,
              undefined,
            )"
            :key="salary?.salaryId ?? `empty-${i}`"
          >
            <Payslip
              v-if="salary"
              :salary="salary"
              wrapper-class="w-full h-full"
              title-class="font-cursive font-bold"
              headline-class="font-cursive"
              label-class="font-cursive"
            />
            <div v-if="!salary" class="min-w-82 w-full h-full m-4"></div>
          </template>
        </div>
        <div class="h-10 flex justify-end items-end px-4">
          <AnchorLink
            link="/salary/payslip"
            text="View All Payslips"
            target="_self"
            anchor-class="font-cursive"
          />
        </div>
      </Panel>
    </PanelStack>
  </div>
</template>

<script setup lang="ts">
import type { Overview, Salary } from "~/generated/api/client";
import { useCommonStore } from "~/stores/common";
import { useSettingStore } from "~/stores/setting";
import { useSalaryStore } from "~/stores/salary";
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import Tabs from "~/components/common/Tabs.vue";
import SelectBox from "~/components/common/SelectBox.vue";
import AnchorLink from "~/components/common/AnchorLink.vue";
import Button from "~/components/common/Button.vue";
import TransitionGraph from "~/components/common/graph/Transition.vue";
import AnnualComparer from "~/components/salary/AnnualComparer.vue";
import OverviewCompareGraph from "~/components/salary/OverviewCompareGraph.vue";
import OverviewCompareSummary from "~/components/salary/OverviewCompareSummary.vue";
import StructureCompositionGraph from "~/components/salary/StructureCompositionGraph.vue";
import StructureCompositionSummary from "~/components/salary/StructureCompositionSummary.vue";
import Payslip from "~/components/salary/Payslip.vue";
import {
  getFinancialYears,
  filterFinancialYears,
  filterSalaryByFinancialYears,
  aggregateAnnually,
  aggregateCompareData,
  aggregateStructureSummary,
  aggregateStructureSummaryOfMonth,
} from "~/utils/salary";
import { trimArray } from "~/utils/array";
import { withErrorHandling } from "~/utils/api-call";

const commonStore = useCommonStore();
const settingStore = useSettingStore();
const salaryStore = useSalaryStore();

onMounted(async () => {
  await withErrorHandling(() => salaryStore.fetchSalary(), commonStore);
});

// 設定取得
const financialYearStartMonth = computed(
  () => settingStore.setting?.salary.financialYearStartMonth ?? 1,
);
const transitionItemCount = computed(
  () => settingStore.setting?.salary.transitionItemCount ?? 1,
);
const compareDataColors = computed(() => {
  const colors = settingStore.setting?.salary.compareDataColors ?? [];
  return [colors?.[0] ?? "#ddd", colors?.[1] ?? "#ddd", colors?.[2] ?? "#ddd"];
});

// 年度関連のプロパティ
const financialYears = computed(() =>
  getFinancialYears(salaryStore.salaries ?? [], financialYearStartMonth.value),
);
const baseFinancialYear = ref(financialYears.value.at(-1) ?? "");
watch(
  () => financialYears.value,
  () => (baseFinancialYear.value = financialYears.value.at(-1) ?? ""),
);
const targetFinancialYears = computed(() =>
  filterFinancialYears(financialYears.value, baseFinancialYear.value),
);

// 年度概要のプロパティ
const aggregateOverviewAnnually = (key: keyof Overview) =>
  trimArray(
    targetFinancialYears.value,
    settingStore.setting?.salary.transitionItemCount ?? 1,
    { from: "end" },
  ).map((year) => {
    return aggregateAnnually(
      salaryStore.salaries ?? [],
      (salary) => salary.overview?.[key],
      year,
      financialYearStartMonth.value,
    );
  });
const annualIncomes = computed(() => {
  const grossIncomes = aggregateOverviewAnnually("grossIncome");
  const bonuses = aggregateOverviewAnnually("bonus");
  return grossIncomes.map((val, index) => val + (bonuses?.[index] ?? 0));
});
const annualOvertime = computed(() => aggregateOverviewAnnually("overtime"));

// 比較データのプロパティ
type TabSlot =
  | "grossIncome"
  | "netIncome"
  | "operatingTime"
  | "overtime"
  | "bonus";
const aggregateCompareDataWrapper = (key: TabSlot) =>
  aggregateCompareData(
    salaryStore.salaries ?? [],
    trimArray(targetFinancialYears.value, 3, { from: "end" }),
    key,
    compareDataColors.value,
    financialYearStartMonth.value,
  );
const compareData = computed(() => {
  return {
    grossIncome: aggregateCompareDataWrapper("grossIncome"),
    netIncome: aggregateCompareDataWrapper("netIncome"),
    operatingTime: aggregateCompareDataWrapper("operatingTime"),
    overtime: aggregateCompareDataWrapper("overtime"),
    bonus: aggregateCompareDataWrapper("bonus"),
  };
});
const incomeMaxRange = computed(() => {
  const maxValue = compareData.value.grossIncome.reduce(
    (max: number, dataset) => Math.max(max, ...dataset.data),
    0,
  );
  return Math.ceil(maxValue / 100000) * 100000;
});
const selectedTab = ref<TabSlot>("grossIncome");
const onChangeTab = (slot: string) => {
  selectedTab.value = slot as TabSlot;
};
// 給与構成のプロパティ
// 月を選択すると当該月、再度同じ月を選択すると年度合計に戻る
const selectedStructureMonth = ref<number | null>(null);
watch(
  () => [baseFinancialYear.value, financialYearStartMonth.value],
  () => (selectedStructureMonth.value = null),
);
const onClickStructureMonth = (index: number) => {
  selectedStructureMonth.value =
    selectedStructureMonth.value === index ? null : index;
};
const structureSummary = computed(() =>
  selectedStructureMonth.value === null
    ? aggregateStructureSummary(
        salaryStore.salaries ?? [],
        baseFinancialYear.value,
        financialYearStartMonth.value,
      )
    : aggregateStructureSummaryOfMonth(
        salaryStore.salaries ?? [],
        baseFinancialYear.value,
        financialYearStartMonth.value,
        selectedStructureMonth.value,
      ),
);

const summaryData = computed<
  { label: string; value: number; color: string }[]
>(() => {
  const targetData = compareData.value[selectedTab.value];
  return targetData.toReversed().map((dataset) => ({
    label: dataset.label,
    value: dataset.data.reduce((sum, value) => sum + value, 0),
    color: Array.isArray(dataset.backgroundColor)
      ? (dataset.backgroundColor[0] ?? "#ddd")
      : dataset.backgroundColor,
  }));
});
</script>
