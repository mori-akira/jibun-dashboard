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
            :class="{ active: isActive('/') }"
            to="/"
          >
            <Icon name="tabler:home" class="nav-icon" />
            <span class="font-cursive ml-2">Home</span>
          </NuxtLink>
        </li>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('/salary') }"
            to="/salary"
          >
            <Icon name="tabler:report-money" class="nav-icon" />
            <span class="font-cursive ml-2">Salary</span>
          </NuxtLink>
        </li>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('/financial-asset') }"
            to="/financial-asset"
          >
            <Icon name="tabler:chart-pie" class="nav-icon" />
            <span class="font-cursive ml-2">Financial Asset</span>
          </NuxtLink>
        </li>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('/qualification') }"
            to="/qualification"
          >
            <Icon name="tabler:certificate" class="nav-icon" />
            <span class="font-cursive ml-2">Qualification</span>
          </NuxtLink>
        </li>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('/vocabulary') }"
            to="/vocabulary"
          >
            <Icon name="tabler:book" class="nav-icon" />
            <span class="font-cursive ml-2">Vocabulary</span>
          </NuxtLink>
        </li>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('/cardbook') }"
            to="/cardbook"
          >
            <Icon name="tabler:books" class="nav-icon" />
            <span class="font-cursive ml-2">Cardbook</span>
          </NuxtLink>
        </li>
        <li>
          <NuxtLink
            class="text-gray-900"
            :class="{ active: isActive('/weight') }"
            to="/weight"
          >
            <Icon name="tabler:scale" class="nav-icon" />
            <span class="font-cursive ml-2">Weight</span>
          </NuxtLink>
        </li>
      </ul>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { useRoute } from "#app";
import { useCommonStore } from "~/stores/common";

const route = useRoute();
const commonStore = useCommonStore();
const isActive = (base: string) =>
  base === "/"
    ? route.path === base || route.path === ""
    : route.path === base || route.path.startsWith(base + "/");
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
