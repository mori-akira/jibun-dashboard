<template>
  <div>
    <Breadcrumb :items="[{ text: 'Weight', iconName: 'tabler:scale' }]" />
    <WeightDashboard mobile panel-class="w-full !mx-0 ml-2 !p-3" />
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import WeightDashboard from "~/components/weight/WeightDashboard.vue";

definePageMeta({
  layout: "mobile",
});
</script>
