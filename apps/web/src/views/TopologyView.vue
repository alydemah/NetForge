<script setup lang="ts">
import { onMounted, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useFirewallStore } from '@/stores/firewalls'
import { useTopologyStore } from '@/stores/topology'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import TopologyCanvas from '@/components/topology/TopologyCanvas.vue'
import TopologyControls from '@/components/topology/TopologyControls.vue'
import NodeDetail from '@/components/topology/NodeDetail.vue'

const route = useRoute()
const firewallStore = useFirewallStore()
const topologyStore = useTopologyStore()

const firewallId = computed(() => {
  return (route.params.firewallId as string) || firewallStore.activeFirewallId
})

async function loadTopology() {
  if (!firewallId.value) return
  await topologyStore.fetchTopology(firewallId.value)
}

watch(firewallId, loadTopology)

onMounted(async () => {
  if (!firewallStore.firewalls.length) {
    await firewallStore.fetchFirewalls()
  }
  await loadTopology()
})
</script>

<template>
  <div class="flex h-full gap-4">
    <div class="flex flex-1 flex-col">
      <TopologyControls
        v-if="topologyStore.nodes.length > 0"
        :firewall-id="firewallId!"
        class="mb-4"
      />

      <LoadingSpinner v-if="topologyStore.loading" size="lg" />

      <EmptyState
        v-else-if="!topologyStore.nodes.length"
        title="No topology data"
        description="Sync your firewall to build the network topology."
      >
        <button
          v-if="firewallId"
          class="btn-primary"
          @click="firewallStore.syncFirewall(firewallId!)"
        >
          Sync Now
        </button>
      </EmptyState>

      <TopologyCanvas
        v-else
        :nodes="topologyStore.nodes"
        :edges="topologyStore.edges"
        class="flex-1"
        @node-select="topologyStore.selectNode"
      />
    </div>

    <NodeDetail
      v-if="topologyStore.selectedNode"
      :node="topologyStore.selectedNode"
      class="w-80 shrink-0"
      @close="topologyStore.selectNode(null)"
    />
  </div>
</template>
