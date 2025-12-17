<template>
  <div
    class="flex w-full items-center justify-between gap-3 rounded-lg bg-secondary/50 p-3 transition-colors hover:bg-secondary/70"
  >
    <div class="flex items-center gap-3">
      <div
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-background shadow-sm ring-1 ring-border/50"
      >
        <slot name="icon" />
      </div>
      <div class="flex flex-col">
        <p class="font-medium">
          <slot name="title" />
        </p>
        <p class="text-xs text-muted-foreground">
          <slot name="description" />
        </p>
      </div>
    </div>
    <slot />
  </div>
</template>
