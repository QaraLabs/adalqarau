<template>
  <div class="pt-8">
    <h1 class="container text-xl font-medium md:text-3xl">
      <slot name="title"></slot>
    </h1>
    <div class="py-4"></div>
    <div class="bg-background">
      <div class="container py-3 sm:py-6">
        <slot></slot>
      </div>
    </div>
  </div>
</template>
