<script setup lang="ts">
import {
  SidebarProvider,
  SidebarInset,
  SidebarTrigger,
} from "@/shared/ui/sidebar";
import { AppSidebar } from "@/widgets/app-sidebar";
import { AppHeader } from "@/widgets/app-header";
import { AppFooter } from "@/widgets/app-footer";
</script>

<template>
  <SidebarProvider>
    <AppSidebar />
    <SidebarInset>
      <div class="flex items-center gap-2 px-4">
        <AppHeader />
      </div>

      <div class="flex flex-1 flex-col gap-4 p-4 pt-0">
        <RouterView />
        <AppFooter class="mt-auto" />
      </div>
    </SidebarInset>
  </SidebarProvider>
</template>
