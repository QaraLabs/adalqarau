<script setup lang="ts">
import { SidebarProvider, SidebarInset } from "@/shared/ui/sidebar";
import { AppSidebar } from "@/widgets/app-sidebar";
import { AppHeader } from "@/widgets/app-header";
import { AppFooter } from "@/widgets/app-footer";
import { CommandPalette } from "@/widgets/command-palette";
</script>

<template>
  <SidebarProvider>
    <AppSidebar />
    <SidebarInset>
      <div class="flex items-center gap-2 px-4">
        <AppHeader />
      </div>

      <div class="flex min-w-0 flex-1 flex-col gap-4 p-4 pt-0">
        <RouterView v-slot="{ Component }">
          <Transition name="page" mode="out-in">
            <component :is="Component" />
          </Transition>
        </RouterView>
        <AppFooter class="mt-auto" />
      </div>
    </SidebarInset>
    <CommandPalette />
  </SidebarProvider>
</template>
