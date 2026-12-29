<template>
  <nav
    :class="[
      'w-64 bg-gray-100 pt-16 px-4 border-r-4 border-[#666] min-h-screen',
      { closed: !commonStore.isNavOpen },
    ]"
  >
    <div
      :class="['toggle-area', { closed: !commonStore.isNavOpen }]"
      @click="commonStore.toggleNav"
    >
      <Icon name="tabler:caret-left-filled" class="toggle-icon" />
    </div>
    <div :class="['content-area', { closed: !commonStore.isNavOpen }]">
      <ul>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('') }"
            :to="`/share/${token}`"
          >
            <Icon name="tabler:home" class="nav-icon" />
            <span class="font-cursive ml-2">Home</span>
          </NuxtLink>
        </li>
        <li v-if="isShared('salary')">
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('salary') }"
            :to="`/share/${token}/salary`"
          >
            <Icon name="tabler:report-money" class="nav-icon" />
            <span class="font-cursive ml-2">Salary</span>
          </NuxtLink>
        </li>
        <li v-if="isShared('financialAsset')">
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('financial-asset') }"
            :to="`/share/${token}/financial-asset`"
          >
            <Icon name="tabler:chart-pie" class="nav-icon" />
            <span class="font-cursive ml-2">Financial Asset</span>
          </NuxtLink>
        </li>
        <li v-if="isShared('qualification')">
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('qualification') }"
            :to="`/share/${token}/qualification`"
          >
            <Icon name="tabler:certificate" class="nav-icon" />
            <span class="font-cursive ml-2">Qualification</span>
          </NuxtLink>
        </li>
        <li v-if="isShared('vocabulary')">
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('vocabulary') }"
            :to="`/share/${token}/vocabulary`"
          >
            <Icon name="tabler:book" class="nav-icon" />
            <span class="font-cursive ml-2">Vocabulary</span>
          </NuxtLink>
        </li>
      </ul>
    </div>
  </nav>
</template>

<script setup lang="ts">
import type { Ref } from "vue";
import type { SharedLinkBaseDataTypesEnum } from "~/generated/api/client";
import { useRoute } from "#app";
import { useCommonStore } from "~/stores/common";

const route = useRoute();
const commonStore = useCommonStore();
const token = computed(() => route.params.token as string);
const sharedDataTypes = inject<Ref<SharedLinkBaseDataTypesEnum[] | null>>(
  "sharedDataTypes",
  ref(null),
);
// 共有リンク情報の取得前は表示しない（アクセス不可の画面を一瞬表示させないため）
const isShared = (dataType: SharedLinkBaseDataTypesEnum) =>
  sharedDataTypes.value?.includes(dataType) ?? false;
const isActive = (segment: string) => {
  const base = `/share/${token.value}`;
  if (segment === "") {
    return route.path === base;
  }
  return route.path.startsWith(`${base}/${segment}`);
};
</script>

<style lang="css" scoped>
nav {
  transition: 0.5s;
}

nav.closed {
  width: 13px;
  padding: 0;
}

ul {
  list-style-type: none;
  padding: 0;
}

a {
  display: inline-block;
  width: stretch;
  padding: 0.2rem 1rem;
  margin-bottom: 15px;
  border-radius: 0.5rem;
  text-decoration: none;
  font-weight: bold;
}

a:hover {
  background-color: #00000033;
  cursor: pointer;
  text-decoration: underline;
}

a.active {
  background-color: #00000033;
  text-decoration: underline;
}

a.active:hover {
  cursor: unset;
}

.toggle-area {
  position: fixed;
  top: calc(50vh - 1rem);
  left: calc(16rem - 0.8rem);
  width: 1.4rem;
  height: 1.4rem;
  background-color: #fff;
  border: #666 3px solid;
  border-radius: 50%;
  transition: 0.5s;
}

.toggle-area:hover {
  cursor: pointer;
  background-color: #ddd;
}

.toggle-area.closed {
  left: 0px;
}

.toggle-area.closed .toggle-icon {
  transform: translate(-1px, -1px) scaleX(-1);
}

.toggle-area .toggle-icon {
  font-size: 1.2rem;
  color: #333;
  transform: translate(-1px, -1px);
}

.content-area {
  width: 14rem;
  transition: 0.5s;
}

.content-area.closed {
  transform: translateX(-14rem);
}

.nav-icon {
  transform: translate(-1px, 4px);
  font-size: 1.3rem;
}
</style>
