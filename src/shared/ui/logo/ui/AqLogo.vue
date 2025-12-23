<script setup lang="ts">
withDefaults(
  defineProps<{
    size?: number;
    color?: string;
  }>(),
  {
    size: 32,
    color: "#6366F1",
  },
);
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 32 32"
    :width="size"
    :height="size"
  >
    <circle cx="14" cy="14" r="11" fill="none" :stroke="color" stroke-width="2" />
    <line
      x1="22"
      y1="22"
      x2="29"
      y2="29"
      :stroke="color"
      stroke-width="2.5"
      stroke-linecap="round"
    />
    <text
      x="14"
      y="18"
      font-family="system-ui"
      font-size="9"
      font-weight="700"
      :fill="color"
      text-anchor="middle"
    >
      AQ
    </text>
  </svg>
</template>
