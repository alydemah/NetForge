<script setup lang="ts">
import { onMounted, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useFirewallStore } from '@/stores/firewalls'
import { useRulesStore } from '@/stores/rules'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import RuleTable from '@/components/rules/RuleTable.vue'
import RuleAudit from '@/components/rules/RuleAudit.vue'

const route = useRoute()
const firewallStore = useFirewallStore()
const rulesStore = useRulesStore()

const firewallId = computed(() => {
  return (route.params.firewallId as string) || firewallStore.activeFirewallId
})

async function loadRules() {
  if (!firewallId.value) return
  await rulesStore.fetchRules(firewallId.value)
}

watch(firewallId, loadRules)

onMounted(async () => {
  if (!firewallStore.firewalls.length) {
    await firewallStore.fetchFirewalls()
  }
  await loadRules()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-4">
        <input
          v-model="rulesStore.searchQuery"
          class="input max-w-xs"
          placeholder="Search rules..."
          @input="loadRules"
        />
        <select v-model="rulesStore.filterAction" class="input max-w-[150px]" @change="loadRules">
          <option value="">All actions</option>
          <option value="pass">Pass</option>
          <option value="block">Block</option>
          <option value="reject">Reject</option>
        </select>
      </div>
      <button
        v-if="firewallId"
        class="btn-secondary"
        @click="rulesStore.auditRules(firewallId!)"
      >
        Audit Rules
      </button>
    </div>

    <LoadingSpinner v-if="rulesStore.loading" size="lg" />

    <EmptyState
      v-else-if="!rulesStore.rules.length"
      title="No firewall rules found"
      description="This firewall doesn't have any filter rules configured."
    />

    <RuleTable v-else :rules="rulesStore.rules" />

    <RuleAudit
      v-if="rulesStore.auditResult"
      :result="rulesStore.auditResult"
    />
  </div>
</template>
