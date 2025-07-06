<template>
  <li
    class="divide flex w-full flex-wrap items-center justify-between gap-2 divide-border rounded-lg bg-background py-2"
  >
    <div class="flex items-center gap-2">
      <slot name="icon"></slot>
      <div class="flex flex-col">
        <p><slot name="title"></slot></p>
        <p class="text-xs text-muted-foreground">
          <slot name="description"></slot>
        </p>
      </div>
    </div>
    <slot></slot>
  </li>
</template>
