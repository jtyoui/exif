<script setup lang="ts">
import { computed } from "vue";

type FolderVariant = "source" | "destination";

const props = withDefaults(
  defineProps<{
    size?: number;
    variant?: FolderVariant;
  }>(),
  {
    size: 16,
    variant: "source",
  },
);

const palette = computed(() => {
  if (props.variant === "destination") {
    return {
      body: "#6CB4EE",
      bodyLight: "#8FC7F5",
      flap: "#4A9AD8",
      stroke: "#2E7DB5",
      highlight: "#C8E6FF",
    };
  }

  return {
    body: "#FFC83D",
    bodyLight: "#FFD966",
    flap: "#F5B800",
    stroke: "#D4A017",
    highlight: "#FFF3B0",
  };
});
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
      d="M1.5 4.5C1.5 3.67 2.17 3 3 3h3.17L7.5 4.5H13c.83 0 1.5.67 1.5 1.5v6c0 .83-.67 1.5-1.5 1.5H3c-.83 0-1.5-.67-1.5-1.5v-7Z"
      :fill="palette.body"
      :stroke="palette.stroke"
      stroke-width="0.5"
    />
    <path
      d="M1.5 5.5h13v7c0 .83-.67 1.5-1.5 1.5H3c-.83 0-1.5-.67-1.5-1.5v-7Z"
      :fill="palette.bodyLight"
    />
    <path
      d="M3 3h3.17L7.5 4.5H13c.55 0 1 .45 1 1v.5H1.5V5c0-.83.67-1.5 1.5-1.5Z"
      :fill="palette.flap"
    />
    <path
      d="M2 6.5h12v.75H2V6.5Z"
      :fill="palette.highlight"
      opacity="0.6"
    />
  </svg>
</template>
