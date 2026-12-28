<template>
  <div>
    <div class="flex justify-between">
      <Breadcrumb
        :items="[
          {
            text: 'Financial Asset',
            iconName: 'tabler:chart-pie',
            link: '/financial-asset',
          },
          { text: 'Holdings', iconName: 'tabler:list' },
        ]"
      />
      <div class="flex items-center mr-4">
        <Button
          type="navigation"
          size="small"
          button-class="w-32"
          @click:button="() => navigateTo('/financial-asset/import')"
        >
          <Icon name="tabler:file-import" class="text-base translate-y-0.5" />
          <span class="font-cursive ml-2">Import</span>
        </Button>
      </div>
    </div>

    <ConditionPanel
      v-model:keyword="condition.keyword"
      :condition="condition"
      :selectors="selectors"
      @click:option="onClickOption"
    />

    <SummaryPanel
      :valuation="totals.valuation"
      :cost="totals.cost"
      :last-month-valuation="lastMonthValuation"
    />

    <Panel wrapper-class="overflow-x-auto">
      <div class="flex justify-between items-start">
        <h3>
          <Icon name="tabler:list" class="adjust-icon-4" />
          <span class="font-cursive font-bold ml-2">Holdings</span>
        </h3>
        <div class="flex items-center">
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
          <Button
            type="navigation"
            size="small"
            button-class="w-32"
            wrapper-class="ml-2"
            @click:button="() => navigateTo('/financial-asset/holdings/edit')"
          >
            <Icon
              name="tabler:database-edit"
              class="text-base translate-y-0.5"
            />
            <span class="font-cursive ml-2">Edit</span>
          </Button>
        </div>
      </div>

      <div class="relative mt-4">
        <HoldingsTable
          :securities="securities"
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
import Panel from "~/components/common/Panel.vue";
import SummaryPanel from "~/components/financial-asset/SummaryPanel.vue";
import ConditionPanel from "~/components/financial-asset/holdings/ConditionPanel.vue";
import HoldingDetail from "~/components/financial-asset/holdings/HoldingDetail.vue";
import HoldingsTable from "~/components/financial-asset/holdings/HoldingsTable.vue";
import { useHoldings } from "~/composables/financial-asset/useHoldings";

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
