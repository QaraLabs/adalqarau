<script setup lang="ts">
import Schedule from "./ui/Schedule.vue";
import PageWrapper from "@/entities/page/ui/PageWrapper.vue";
import { Header } from "@/widgets/header";
import { Footer } from "@/widgets/footer";
</script>

<template>
  <PageWrapper>
    <Header />
    <Schedule />
    <Footer />
  </PageWrapper>
</template>
