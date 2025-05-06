<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  value: number
  unit: string
  label: string
  trend?: 'up' | 'down' | 'stable'
}>()

const formattedValue = computed(() => {
  if (props.unit === 'bytes') return formatBytes(props.value)
  if (props.unit === '%') return `${props.value.toFixed(1)}%`
  if (props.unit === 'ms') return `${props.value.toFixed(1)}ms`
  return `${props.value}`
})

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(1))} ${sizes[i]}`
}
</script>

<template>
  <div class="flex flex-col items-center rounded-lg bg-surface-800 px-3 py-2">
    <span class="text-xs text-surface-300">{{ label }}</span>
    <span class="text-sm font-semibold text-surface-100">{{ formattedValue }}</span>
  </div>
</template>
