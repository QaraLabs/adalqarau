<script setup lang="ts">
import { Header } from "@/widgets/header";
import { Footer } from "@/widgets/footer";
</script>

<template>
  <Header />
  <div class="bg-secondary">
    <main class="flex w-full flex-col">
      <RouterView />
    </main>
  </div>
  <Footer />
</template>
