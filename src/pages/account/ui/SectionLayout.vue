<template>
  <section class="max-w-full space-y-6 md:max-w-2xl">
    <div>
      <h1 class="text-xl font-medium">
        <slot name="title"></slot>
      </h1>
      <p class="text-sm text-muted-foreground">
        <slot name="description"></slot>
      </p>
    </div>

    <Separator />

    <ul class="flex flex-col">
      <slot></slot>
    </ul>
  </section>
</template>
