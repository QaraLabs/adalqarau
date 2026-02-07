<script setup lang="ts">
import { Skeleton } from "@/shared/ui/skeleton";
import { AqLogo } from "@/shared/ui/logo";
</script>

<template>
  <div class="flex h-screen w-full overflow-hidden">
    <!-- Left Side - Intro/Welcome (2/3) -->
    <div
      class="hidden w-2/3 flex-col justify-center bg-gradient-to-br from-primary/5 via-primary/10 to-primary/5 p-12 lg:flex"
    >
      <div class="mx-auto max-w-xl">
        <div class="mb-4 flex items-center gap-6">
          <AqLogo :size="96" />
          <h1 class="text-6xl font-bold tracking-tight">AdalQarau</h1>
        </div>
        <p class="mb-12 text-2xl text-muted-foreground">
          Умная система по анализу тендерных закупок
        </p>

        <div class="grid gap-6">
          <div v-for="i in 4" :key="i" class="flex items-start gap-4">
            <Skeleton class="h-10 w-10 shrink-0 rounded-lg" />
            <div class="flex-1">
              <Skeleton class="mb-2 h-5 w-32" />
              <Skeleton class="h-4 w-full" />
            </div>
          </div>
        </div>

        <Skeleton class="mt-12 h-4 w-64" />
      </div>
    </div>

    <!-- Right Side - Login Form Skeleton (1/3) -->
    <div
      class="flex w-full flex-col items-center justify-between p-8 lg:w-1/3 lg:border-l"
    >
      <div class="flex-1" />

      <div class="w-full max-w-sm">
        <!-- Mobile header -->
        <div class="mb-8 flex flex-col items-center lg:hidden">
          <AqLogo :size="48" class="mb-2" />
          <h1 class="text-4xl font-bold">AdalQarau</h1>
          <Skeleton class="mt-2 h-5 w-64" />
        </div>

        <!-- Desktop header -->
        <div class="mb-8 hidden lg:block">
          <Skeleton class="mb-2 h-8 w-48" />
          <Skeleton class="h-4 w-56" />
        </div>

        <!-- Form skeleton -->
        <div class="grid gap-5">
          <div class="grid gap-3">
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-12" />
              <Skeleton class="h-9 w-full rounded-md" />
            </div>
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-14" />
              <Skeleton class="h-9 w-full rounded-md" />
            </div>
            <div class="flex items-center gap-2">
              <Skeleton class="h-4 w-4 rounded" />
              <Skeleton class="h-4 w-40" />
            </div>
          </div>
          <Skeleton class="h-9 w-full rounded-md" />
        </div>

        <div class="mt-8 flex justify-center">
          <Skeleton class="h-3 w-72" />
        </div>
      </div>

      <div class="flex-1" />

      <!-- Footer skeleton -->
      <div class="w-full max-w-sm border-t pt-6">
        <div class="flex flex-wrap justify-center gap-x-5 gap-y-2">
          <Skeleton class="h-4 w-16" />
          <Skeleton class="h-4 w-20" />
          <Skeleton class="h-4 w-28" />
        </div>
      </div>
    </div>
  </div>
</template>
