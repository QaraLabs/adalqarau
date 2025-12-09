<script setup lang="ts">
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Skeleton } from "@/shared/ui/skeleton";
import { useUserStore } from "@/shared/stores/user";
import ConnectedAccountsSection from "./ui/ConnectedAccountsSection.vue";

const userStore = useUserStore();
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle> Аккаунт </PageTitle>
    </PageHeader>
    <PageContent>
      <template v-if="userStore.error">
        {{ userStore.error }}
      </template>
      <template v-else>
        <template v-if="userStore.isPending">
          <div class="max-w-sm space-y-4">
            <Skeleton class="h-10 w-full" />
            <Skeleton class="h-10 w-full" />
          </div>
        </template>
        <template v-else>
          <main class="space-y-10">
            <ConnectedAccountsSection />
          </main>
          <RouterView />
        </template>
      </template>
    </PageContent>
  </Page>
</template>
