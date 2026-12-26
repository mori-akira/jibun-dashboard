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

    <div class="flex-1 w-full mt-4">
      <Panel wrapper-class="w-full ml-2">
        <h3>
          <Icon name="tabler:search" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Condition</span>
        </h3>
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
          wrapper-class="m-4 flex flex-wrap justify-start items-center gap-y-2"
          label-class="w-full font-cursive"
          option-class="mr-2"
          @click:value="(value) => onClickOption(selector.key, value)"
        />
      </Panel>
    </div>

    <div class="flex-1 w-full mt-4">
      <SummaryPanel
        :valuation="totals.valuation"
        :cost="totals.cost"
        :last-month-valuation="lastMonthValuation"
        stacked
        class="w-full ml-2"
      />
    </div>

    <div class="flex-1 w-full mt-4">
      <Panel wrapper-class="w-full ml-2">
        <div class="flex justify-between items-start">
          <h3>
            <Icon name="tabler:list" class="adjust-icon-4" />
            <span class="font-cursive font-bold ml-2">Holdings</span>
          </h3>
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
            <span class="font-bold ml-2">{{
              isUpdatingPrices ? "Updating..." : "Update Prices"
            }}</span>
          </Button>
        </div>

        <div class="relative mt-4">
          <HoldingsTable
            :securities="securities"
            compact
            @click:row="(securityId) => (selectedId = securityId)"
          />
          <LoadingOverlay
            :is-loading="isLoading"
            :fullscreen="false"
            bg-class="bg-black/50"
            wrapper-class="rounded-lg"
          />
        </div>
      </Panel>
    </div>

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
import LoadingOverlay from "~/components/common/LoadingOverlay.vue";
import ModalWindow from "~/components/common/ModalWindow.vue";
import MultiOptionSelector from "~/components/common/MultiOptionSelector.vue";
import Panel from "~/components/common/Panel.vue";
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
