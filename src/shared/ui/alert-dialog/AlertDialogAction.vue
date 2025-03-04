<script setup lang="ts">
import { AlertDialogAction, type AlertDialogActionProps } from "reka-ui";
import { cn } from "@/shared/ui/utils";
import { buttonVariants } from "@/shared/ui/button";

const props = defineProps<AlertDialogActionProps>();
</script>

<template>
  <AlertDialogAction
    v-bind="props"
    :class="cn(buttonVariants(), $attrs.class ?? '')"
  >
    <slot />
  </AlertDialogAction>
</template>
