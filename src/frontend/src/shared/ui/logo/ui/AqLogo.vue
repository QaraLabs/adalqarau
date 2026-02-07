<script setup lang="ts">
import type { HTMLAttributes } from "vue";

const props = withDefaults(
  defineProps<{
    size?: number;
    class?: HTMLAttributes["class"];
  }>(),
  {
    size: 48,
    class: undefined,
  },
);
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 253.49688 252.77744"
    :width="props.size"
    :height="props.size"
    :class="props.class"
  >
    <g transform="translate(88.677631,168.17603)">
      <path
        fill="currentColor"
        d="M27 80Q3 78-18 67A120 120 0 0 1-83-50a119 119 0 0 1 43-83A121 121 0 0 1 146 15l-3-3-4-4 2-6A111 111 0 1 0-70-64c-2 9-2 11-2 23a110 110 0 0 0 49 93 113 113 0 0 0 91 14 118 118 0 0 0 57-37l1-1 3 3 5 4-16 16a123 123 0 0 1-91 29m106-51-9-8-16-16-8-8-3 1a51 51 0 0 1-55-18q-9-13-11-27v-19q5-23 23-35l12-6a50 50 0 0 1 64 32 58 58 0 0 1-13 61l-3 2 15 16 15 15-7 9q-1 3-4 1M88-15l9-3q8-5 14-15 4-9 4-22 1-9-2-16-5-12-14-18-14-9-29-3-16 9-20 29-3 18 5 32t23 16zm-12-4-3-1v-41h13v42H76m14-1v-55h13v48l-2 2-8 5zm-24-3-8-11-1-2-1-7v-7h6l6 1v27zM-60-2l39-106H3v1L41-5l1 3H21l-4-11-5-12h-43l-8 20-1 3h-20M6-42-5-72l-4-13-16 43z"
      />
    </g>
  </svg>
</template>
