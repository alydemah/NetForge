<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRulesStore } from '@/stores/rules'
import type { SimulationResult } from '@netforge/shared-types'

const props = defineProps<{
  firewallId: string
}>()

const emit = defineEmits<{
  close: []
}>()

const rulesStore = useRulesStore()
const simulating = ref(false)
const result = ref<SimulationResult | null>(null)
const error = ref<string | null>(null)

const form = reactive({
  interface: '',
  action: 'block' as 'pass' | 'block' | 'reject',
  direction: 'in',
  source: '',
  destination: '',
  protocol: 'any',
  description: '',
})

async function handleSimulate() {
  simulating.value = true
  error.value = null
  result.value = null

  try {
    result.value = await rulesStore.simulateRule(props.firewallId, {
      action: 'add',
      rule: {
        interface: form.interface,
        action: form.action,
        direction: form.direction,
        source: form.source,
        destination: form.destination,
        protocol: form.protocol,
        description: form.description,
      },
    })
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Simulation failed'
  } finally {
    simulating.value = false
  }
}
</script>

<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60" @click.self="emit('close')">
    <div class="w-full max-w-lg rounded-xl border border-surface-700 bg-surface-900 p-6">
      <h2 class="text-lg font-semibold text-white">Simulate Rule Change</h2>

      <form class="mt-4 space-y-4" @submit.prevent="handleSimulate">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="label">Interface</label>
            <input v-model="form.interface" class="input" placeholder="lan" />
          </div>
          <div>
            <label class="label">Action</label>
            <select v-model="form.action" class="input">
              <option value="pass">Pass</option>
              <option value="block">Block</option>
              <option value="reject">Reject</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="label">Source</label>
            <input v-model="form.source" class="input" placeholder="10.0.0.0/24" />
          </div>
          <div>
            <label class="label">Destination</label>
            <input v-model="form.destination" class="input" placeholder="192.168.1.0/24" />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="label">Protocol</label>
            <select v-model="form.protocol" class="input">
              <option value="any">Any</option>
              <option value="tcp">TCP</option>
              <option value="udp">UDP</option>
              <option value="icmp">ICMP</option>
            </select>
          </div>
          <div>
            <label class="label">Direction</label>
            <select v-model="form.direction" class="input">
              <option value="in">In</option>
              <option value="out">Out</option>
            </select>
          </div>
        </div>

        <div>
          <label class="label">Description</label>
          <input v-model="form.description" class="input" placeholder="Block IoT from LAN" />
        </div>

        <div v-if="error" class="rounded bg-red-900/20 px-3 py-2 text-sm text-red-400">
          {{ error }}
        </div>

        <!-- Simulation Result -->
        <div v-if="result" class="space-y-3 rounded-lg border border-surface-700 p-4">
          <div class="flex items-center gap-2">
            <span class="text-sm font-medium text-white">Simulation Result</span>
            <span class="rounded-full bg-primary-400/20 px-2 py-0.5 text-xs text-primary-400">
              {{ result.status }}
            </span>
          </div>

          <div class="text-sm text-surface-300">
            Affected devices: {{ result.impact.affected_devices }}
          </div>

          <div v-if="result.impact.conflicts.length" class="space-y-1">
            <span class="text-xs font-medium text-red-400">Conflicts:</span>
            <div v-for="(c, i) in result.impact.conflicts" :key="i" class="text-xs text-red-300">
              {{ c }}
            </div>
          </div>

          <div v-if="result.impact.warnings.length" class="space-y-1">
            <span class="text-xs font-medium text-orange-400">Warnings:</span>
            <div v-for="(w, i) in result.impact.warnings" :key="i" class="text-xs text-orange-300">
              {{ w }}
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-3">
          <button type="button" class="btn-secondary" @click="emit('close')">Close</button>
          <button type="submit" class="btn-primary" :disabled="simulating">
            {{ simulating ? 'Simulating...' : 'Run Simulation' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
