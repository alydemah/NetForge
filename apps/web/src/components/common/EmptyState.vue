<script setup lang="ts">
defineProps<{
  title: string
  description?: string
  icon?: string
}>()
</script>

<template>
  <div class="flex flex-col items-center justify-center py-12 text-center">
    <div class="mb-4 rounded-full bg-surface-800 p-4">
      <svg class="h-8 w-8 text-surface-300" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <path d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
      </svg>
    </div>
    <h3 class="text-lg font-medium text-surface-100">{{ title }}</h3>
    <p v-if="description" class="mt-1 text-sm text-surface-300">{{ description }}</p>
    <div class="mt-4">
      <slot />
    </div>
  </div>
</template>
