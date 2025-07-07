<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { Separator } from "@/shared/ui/separator";
import { cn } from "@/shared/ui/utils";

const props = defineProps<{
  class?: HTMLAttributes["class"];
}>();
</script>

<template>
  <section :class="cn('max-w-full space-y-6 md:max-w-2xl', props.class)">
    <div>
      <h1 class="text-xl font-medium">
        <slot name="title"></slot>
      </h1>
      <p class="text-sm text-muted-foreground">
        <slot name="description"></slot>
      </p>
    </div>

    <Separator />

    <ul class="flex flex-col">
      <slot></slot>
    </ul>
  </section>
</template>
