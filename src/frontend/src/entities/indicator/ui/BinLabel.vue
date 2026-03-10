<script setup lang="ts">
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from "@/shared/ui/hover-card";
import { Link } from "@/shared/ui/link";
import type { Company } from "@/shared/api";
import { createCompanyIndicatorsURL } from "@/shared/lib/indicators";

defineProps<{
  item?: Company;
}>();
</script>

<template>
  <template v-if="item?.bin">
    <HoverCard :open-delay="300">
      <HoverCardTrigger>
        <Link :to="createCompanyIndicatorsURL(item.bin)" hover>
          <span class="font-mono">{{ item.bin }}</span>
        </Link>
      </HoverCardTrigger>
      <HoverCardContent v-if="item.fullName">
        <p class="text-sm">
          {{ item.fullName }}
        </p>
      </HoverCardContent>
    </HoverCard>
  </template>
  <template v-else> - </template>
</template>
