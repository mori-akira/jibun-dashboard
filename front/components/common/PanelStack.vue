<template>
  <!-- モバイルは main の左右の余白が不均等(左 1rem・右 2rem)なため、左右の端からの距離が等しくなるよう補正する -->
  <div :class="['flex flex-col gap-4 my-4', mobile ? 'ml-2 -mr-2' : 'mx-4']">
    <slot />
  </div>
</template>

<script setup lang="ts">
/** Panel を縦に並べ、Panel 間と外周の余白を決める。横に並べる行は、中に flex gap-4 の要素を置く */
defineProps<{
  mobile?: boolean;
}>();
</script>
