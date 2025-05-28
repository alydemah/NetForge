<script setup lang="ts">
import type { RuleAuditResult } from '@netforge/shared-types'

defineProps<{
  result: RuleAuditResult
}>()

function severityColor(severity: string): string {
  switch (severity) {
    case 'error': return 'bg-red-400/20 text-red-400 border-red-400/30'
    case 'warning': return 'bg-orange-400/20 text-orange-400 border-orange-400/30'
    default: return 'bg-blue-400/20 text-blue-400 border-blue-400/30'
  }
}
</script>

<template>
  <div class="card">
    <h3 class="font-medium text-white">Rule Audit Results</h3>
    <p class="mt-1 text-sm text-surface-300">
      {{ result.total_rules }} rules analyzed, {{ result.issues.length }} issues found
    </p>

    <div v-if="result.issues.length === 0" class="mt-4 text-sm text-emerald-400">
      No issues found. All rules look good.
    </div>

    <div v-else class="mt-4 space-y-3">
      <div
        v-for="(issue, idx) in result.issues"
        :key="idx"
        :class="['rounded-lg border px-4 py-3', severityColor(issue.severity)]"
      >
        <div class="flex items-center gap-2">
          <span class="text-xs font-medium uppercase">{{ issue.type }}</span>
          <span class="text-xs opacity-60">{{ issue.severity }}</span>
        </div>
        <p class="mt-1 text-sm">{{ issue.message }}</p>
      </div>
    </div>
  </div>
</template>
