<script setup lang="ts">
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from "@/shared/ui/hover-card";
import { Link } from "@/shared/ui/link";
import { createSupplierURL } from "@/shared/lib/use-goszakup";
import type { Company } from "@/shared/lib/use-api";

const props = defineProps<{
  item?: Company;
}>();
</script>

<template>
  <template v-if="item?.pid && parseInt(item.pid)">
    <HoverCard :open-delay="300">
      <HoverCardTrigger>
        <Link :to="createSupplierURL(item.pid)" hover>
          {{ item.bin }}
        </Link>
      </HoverCardTrigger>
      <HoverCardContent>
        <p class="text-sm">
          {{ item.fullName }}
        </p>
      </HoverCardContent>
    </HoverCard>
  </template>
  <template v-else> - </template>
</template>
