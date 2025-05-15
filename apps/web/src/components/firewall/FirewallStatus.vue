<script setup lang="ts">
import { ref } from 'vue'
import type { Firewall, ConnectionTestResult } from '@netforge/shared-types'
import { useFirewallStore } from '@/stores/firewalls'
import StatusBadge from '@/components/common/StatusBadge.vue'

const props = defineProps<{
  firewall: Firewall
}>()

const firewallStore = useFirewallStore()
const testing = ref(false)
const testResult = ref<ConnectionTestResult | null>(null)
const testError = ref<string | null>(null)

async function runTest() {
  testing.value = true
  testResult.value = null
  testError.value = null

  try {
    testResult.value = await firewallStore.testConnection(props.firewall.id)
  } catch (err) {
    testError.value = err instanceof Error ? err.message : 'Connection test failed'
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <div class="card">
    <div class="flex items-center justify-between">
      <h3 class="font-medium text-white">{{ firewall.name }}</h3>
      <StatusBadge :status="firewall.status" />
    </div>

    <div class="mt-3 space-y-2 text-sm">
      <div class="flex justify-between">
        <span class="text-surface-300">URL</span>
        <span class="text-surface-100">{{ firewall.api_url }}</span>
      </div>
      <div class="flex justify-between">
        <span class="text-surface-300">Type</span>
        <span class="text-surface-100 capitalize">{{ firewall.firewall_type }}</span>
      </div>
      <div class="flex justify-between">
        <span class="text-surface-300">TLS Verify</span>
        <span class="text-surface-100">{{ firewall.verify_tls ? 'Yes' : 'No' }}</span>
      </div>
    </div>

    <div class="mt-4">
      <button class="btn-secondary w-full" :disabled="testing" @click="runTest">
        {{ testing ? 'Testing...' : 'Test Connection' }}
      </button>
    </div>

    <div v-if="testResult" class="mt-3 rounded bg-emerald-900/20 px-3 py-2 text-sm text-emerald-400">
      Connected: {{ testResult.version }}
    </div>

    <div v-if="testError" class="mt-3 rounded bg-red-900/20 px-3 py-2 text-sm text-red-400">
      {{ testError }}
    </div>
  </div>
</template>
