<script setup lang="ts">
import { ref } from 'vue'
import { useTopologyStore } from '@/stores/topology'
import { useExport } from '@/composables/useExport'

const props = defineProps<{
  firewallId: string
}>()

const topologyStore = useTopologyStore()
const { exportJSON } = useExport()
const saving = ref(false)

async function handleSaveSnapshot() {
  saving.value = true
  try {
    await topologyStore.saveSnapshot(props.firewallId)
  } finally {
    saving.value = false
  }
}

async function handleSaveLayout() {
  await topologyStore.saveLayout(props.firewallId)
}

function handleExportJSON() {
  exportJSON(
    { nodes: topologyStore.nodes, edges: topologyStore.edges },
    `netforge-topology-${new Date().toISOString().split('T')[0]}`
  )
}
</script>

<template>
  <div class="flex items-center justify-between rounded-lg bg-surface-900 px-4 py-2">
    <div class="flex items-center gap-4">
      <div v-if="topologyStore.summary" class="flex gap-3 text-xs text-surface-300">
        <span>{{ topologyStore.summary.interfaces }} interfaces</span>
        <span>{{ topologyStore.summary.vlans }} VLANs</span>
        <span>{{ topologyStore.summary.devices }} devices</span>
        <span>{{ topologyStore.summary.gateways }} gateways</span>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <button class="btn-secondary text-xs" @click="handleExportJSON">
        Export JSON
      </button>
      <button class="btn-secondary text-xs" @click="handleSaveLayout">
        Save Layout
      </button>
      <button class="btn-primary text-xs" :disabled="saving" @click="handleSaveSnapshot">
        {{ saving ? 'Saving...' : 'Save Snapshot' }}
      </button>
    </div>
  </div>
</template>
