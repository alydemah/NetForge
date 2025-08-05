<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

const props = defineProps<{
  canvasElement?: HTMLElement
}>()

const minimapRef = ref<HTMLCanvasElement>()
let animationFrame: number | null = null

function draw() {
  if (!minimapRef.value || !props.canvasElement) return

  const canvas = minimapRef.value
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const rect = props.canvasElement.getBoundingClientRect()
  const scale = Math.min(canvas.width / rect.width, canvas.height / rect.height) * 0.8

  ctx.clearRect(0, 0, canvas.width, canvas.height)
  ctx.fillStyle = '#0f172a'
  ctx.fillRect(0, 0, canvas.width, canvas.height)

  // Draw viewport indicator
  ctx.strokeStyle = '#3b82f6'
  ctx.lineWidth = 2
  ctx.strokeRect(
    (canvas.width - rect.width * scale) / 2,
    (canvas.height - rect.height * scale) / 2,
    rect.width * scale,
    rect.height * scale
  )
}

onMounted(() => {
  draw()
})

onUnmounted(() => {
  if (animationFrame) cancelAnimationFrame(animationFrame)
})
</script>

<template>
  <div class="rounded-lg border border-surface-800 bg-surface-900 p-2">
    <canvas
      ref="minimapRef"
      width="160"
      height="120"
      class="block rounded"
    />
  </div>
</template>
