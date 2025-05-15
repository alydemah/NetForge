<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useFirewallStore } from '@/stores/firewalls'
import FirewallStatus from '@/components/firewall/FirewallStatus.vue'
import FirewallAddModal from '@/components/firewall/FirewallAddModal.vue'

const firewallStore = useFirewallStore()
const showAddModal = ref(false)

onMounted(async () => {
  await firewallStore.fetchFirewalls()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold text-white">Firewall Connections</h2>
      <button class="btn-primary" @click="showAddModal = true">
        Add Firewall
      </button>
    </div>

    <div v-if="firewallStore.firewalls.length === 0" class="card text-center text-surface-300">
      No firewalls configured. Click "Add Firewall" to get started.
    </div>

    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <FirewallStatus
        v-for="fw in firewallStore.firewalls"
        :key="fw.id"
        :firewall="fw"
      />
    </div>

    <FirewallAddModal
      v-if="showAddModal"
      @close="showAddModal = false"
    />
  </div>
</template>
