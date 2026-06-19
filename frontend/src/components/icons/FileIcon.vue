<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(
  defineProps<{
    size?: number;
  }>(),
  {
    size: 16,
  },
);

const palette = computed(() => ({
  page: "#FFFDF5",
  fold: "#FFC83D",
  stroke: "#D4A017",
  lines: "#F5B800",
}));
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 16 16"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <path
      d="M4 2h5.5L12 4.5V13.5c0 .55-.45 1-1 1H4c-.55 0-1-.45-1-1V3c0-.55.45-1 1-1Z"
      :fill="palette.page"
      :stroke="palette.stroke"
      stroke-width="0.5"
    />
    <path
      d="M9.5 2v2.5H12L9.5 2Z"
      :fill="palette.fold"
      :stroke="palette.stroke"
      stroke-width="0.5"
    />
    <path d="M5 7h6" :stroke="palette.lines" stroke-width="0.8" stroke-linecap="round" />
    <path d="M5 9h6" :stroke="palette.lines" stroke-width="0.8" stroke-linecap="round" />
    <path d="M5 11h4" :stroke="palette.lines" stroke-width="0.8" stroke-linecap="round" />
  </svg>
</template>
