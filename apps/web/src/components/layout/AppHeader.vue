<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useFirewallStore } from '@/stores/firewalls'

const route = useRoute()
const firewallStore = useFirewallStore()

const pageTitle = computed(() => {
  switch (route.name) {
    case 'dashboard': return 'Dashboard'
    case 'topology': return 'Network Topology'
    case 'rules': return 'Firewall Rules'
    case 'network': return 'Network Overview'
    case 'settings': return 'Settings'
    default: return 'NetForge'
  }
})

const activeFirewall = computed(() => firewallStore.activeFirewall)
</script>

<template>
  <header class="flex h-16 items-center justify-between border-b border-surface-800 bg-surface-900 px-6">
    <div class="flex items-center gap-4">
      <h1 class="text-lg font-semibold text-white">{{ pageTitle }}</h1>
      <span
        v-if="activeFirewall"
        class="inline-flex items-center gap-1.5 rounded-full bg-surface-800 px-3 py-1 text-xs font-medium text-surface-300"
      >
        <span
          :class="[
            'h-2 w-2 rounded-full',
            activeFirewall.status === 'online' ? 'bg-emerald-400' : 'bg-red-400',
          ]"
        />
        {{ activeFirewall.name }}
      </span>
    </div>

    <div class="flex items-center gap-3">
      <select
        v-if="firewallStore.firewalls.length > 1"
        :value="firewallStore.activeFirewallId"
        class="input max-w-[200px]"
        @change="firewallStore.setActive(($event.target as HTMLSelectElement).value)"
      >
        <option
          v-for="fw in firewallStore.firewalls"
          :key="fw.id"
          :value="fw.id"
        >
          {{ fw.name }}
        </option>
      </select>
    </div>
  </header>
</template>
