<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: string
}>()

const statusConfig = computed(() => {
  switch (props.status) {
    case 'online':
    case 'up':
    case 'connected':
      return { color: 'bg-emerald-400/20 text-emerald-400', dot: 'bg-emerald-400' }
    case 'offline':
    case 'down':
      return { color: 'bg-red-400/20 text-red-400', dot: 'bg-red-400' }
    case 'error':
      return { color: 'bg-orange-400/20 text-orange-400', dot: 'bg-orange-400' }
    default:
      return { color: 'bg-surface-700 text-surface-300', dot: 'bg-surface-300' }
  }
})
</script>

<template>
  <span
    :class="[
      'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium',
      statusConfig.color,
    ]"
  >
    <span :class="['h-1.5 w-1.5 rounded-full', statusConfig.dot]" />
    {{ status }}
  </span>
</template>
