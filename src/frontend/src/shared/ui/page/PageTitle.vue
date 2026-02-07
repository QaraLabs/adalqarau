<script setup lang="ts">
import type { PrimitiveProps } from "reka-ui";
import type { HTMLAttributes } from "vue";
import { Primitive } from "reka-ui";
import { cn } from "@/shared/ui/utils";

const props = withDefaults(
  defineProps<
    PrimitiveProps & {
      class?: HTMLAttributes["class"];
    }
  >(),
  {
    as: "h1",
    class: undefined,
  },
);
</script>

<template>
  <Primitive
    data-slot="page-title"
    :as="as"
    :as-child="asChild"
    :class="cn('text-[28px] leading-9.5 font-medium sm:h-10', props.class)"
  >
    <slot />
  </Primitive>
</template>
