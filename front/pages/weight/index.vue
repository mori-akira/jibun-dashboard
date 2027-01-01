<template>
  <div>
    <Breadcrumb :items="[{ text: 'Weight', iconName: 'tabler:scale' }]" />
    <WeightDashboard />
  </div>
</template>

<script setup lang="ts">
import Breadcrumb from "~/components/common/Breadcrumb.vue";
import WeightDashboard from "~/components/weight/WeightDashboard.vue";
</script>
