<template>
  <div>
    <Breadcrumb
      :items="[
        {
          text: 'Financial Asset',
          iconName: 'tabler:chart-pie',
          link: '/m/financial-asset',
        },
        { text: 'Holdings', iconName: 'tabler:list' },
      ]"
    />

    <PanelStack mobile>
      <Panel title="Condition" icon="tabler:search">
        <TextBox
          v-model="condition.keyword"
          label="Keyword"
          wrapper-class="m-4 items-center"
          label-class="w-20 font-cursive"
          input-wrapper-class="flex-1 min-w-0"
        />
        <MultiOptionSelector
          v-for="selector in selectors"
          :key="selector.key"
          :label="selector.label"
          :options="Object.values(selector.labels)"
          :values="Object.keys(selector.labels)"
          :selected-options="condition[selector.key]"
          wrapper-class="m-4 flex flex-wrap justify-start items-center gap-2"
          label-class="w-full font-cursive"
          @click:value="(value) => onClickOption(selector.key, value)"
        />
      </Panel>

      <SummaryPanel
        :valuation="totals.valuation"
        :cost="totals.cost"
        :last-month-valuation="lastMonthValuation"
        stacked
      />

      <Panel title="Holdings" icon="tabler:list">
        <template #action>
          <Button
            type="action"
            size="small"
            :disabled="isUpdatingPrices"
            @click:button="onUpdatePrices"
          >
            <Icon
              name="tabler:refresh"
              :class="[
                'text-base translate-y-0.5',
                { 'animate-spin': isUpdatingPrices },
              ]"
            />
            <span class="ml-2">{{
              isUpdatingPrices ? "Updating..." : "Update Prices"
            }}</span>
          </Button>
        </template>

        <div class="mt-4">
          <HoldingsTable
            :securities="securities"
            :is-loading="isLoading"
            compact
            @click:row="(securityId) => (selectedId = securityId)"
          />
        </div>
      </Panel>
    </PanelStack>

    <ModalWindow :show-modal="!!selected" @close="selectedId = undefined">
      <HoldingDetail v-if="selected" :security="selected" />
    </ModalWindow>

    <Dialog
      :show-dialog="showInfoDialog"
      type="info"
      :message="infoDialogMessage"
      button-type="ok"
      @click:ok="onInfoOk"
      @close="onInfoOk"
    />
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import Button from "~/components/common/Button.vue";
import Dialog from "~/components/common/Dialog.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import Panel from "~/components/common/Panel.vue";
import PanelStack from "~/components/common/PanelStack.vue";
import TextBox from "~/components/common/TextBox.vue";
import SummaryPanel from "~/components/financial-asset/SummaryPanel.vue";
import HoldingDetail from "~/components/financial-asset/holdings/HoldingDetail.vue";
import HoldingsTable from "~/components/financial-asset/holdings/HoldingsTable.vue";
import { useHoldings } from "~/composables/financial-asset/useHoldings";

definePageMeta({
  layout: "mobile",
});

const {
  isLoading,
  selectors,
  condition,
  onClickOption,
  totals,
  securities,
  lastMonthValuation,
  selectedId,
  selected,
  isUpdatingPrices,
  onUpdatePrices,
  showInfoDialog,
  infoDialogMessage,
  onInfoOk,
} = useHoldings();
</script>
