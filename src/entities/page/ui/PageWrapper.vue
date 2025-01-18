<template>
  <div class="my-10">
    <div class="-my-10">
      <div class="bg-accent">
        <div class="pt-8"></div>
        <div class="container">
          <h1 class="text-3xl font-semibold md:text-4xl">
            <slot name="title"></slot>
          </h1>
        </div>
        <div class="pb-16"></div>
      </div>
      <div class="-mt-8 bg-background py-3 lg:py-6">
        <div class="container mx-auto">
          <slot></slot>
        </div>
      </div>
    </div>
  </div>
</template>
