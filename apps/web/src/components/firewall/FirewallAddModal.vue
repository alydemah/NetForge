<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useFirewallStore } from '@/stores/firewalls'

const emit = defineEmits<{
  close: []
}>()

const firewallStore = useFirewallStore()
const submitting = ref(false)
const error = ref<string | null>(null)

const form = reactive({
  name: '',
  api_url: '',
  api_key: '',
  api_secret: '',
  verify_tls: false,
})

async function handleSubmit() {
  if (!form.name || !form.api_url || !form.api_key || !form.api_secret) {
    error.value = 'All fields are required'
    return
  }

  submitting.value = true
  error.value = null

  try {
    await firewallStore.createFirewall({
      name: form.name,
      api_url: form.api_url,
      api_key: form.api_key,
      api_secret: form.api_secret,
      verify_tls: form.verify_tls,
    })
    emit('close')
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to add firewall'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60" @click.self="emit('close')">
    <div class="w-full max-w-md rounded-xl border border-surface-700 bg-surface-900 p-6">
      <h2 class="text-lg font-semibold text-white">Add Firewall</h2>

      <form class="mt-4 space-y-4" @submit.prevent="handleSubmit">
        <div>
          <label class="label">Name</label>
          <input v-model="form.name" class="input" placeholder="My OPNsense Router" />
        </div>

        <div>
          <label class="label">API URL</label>
          <input v-model="form.api_url" class="input" placeholder="https://192.168.1.1" />
        </div>

        <div>
          <label class="label">API Key</label>
          <input v-model="form.api_key" class="input" type="password" placeholder="API key from OPNsense" />
        </div>

        <div>
          <label class="label">API Secret</label>
          <input v-model="form.api_secret" class="input" type="password" placeholder="API secret from OPNsense" />
        </div>

        <div class="flex items-center gap-2">
          <input
            v-model="form.verify_tls"
            type="checkbox"
            class="h-4 w-4 rounded border-surface-600 bg-surface-800 text-primary-600"
          />
          <label class="text-sm text-surface-300">Verify TLS certificate</label>
        </div>

        <div v-if="error" class="rounded bg-red-900/20 px-3 py-2 text-sm text-red-400">
          {{ error }}
        </div>

        <div class="flex justify-end gap-3">
          <button type="button" class="btn-secondary" @click="emit('close')">Cancel</button>
          <button type="submit" class="btn-primary" :disabled="submitting">
            {{ submitting ? 'Adding...' : 'Add Firewall' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
