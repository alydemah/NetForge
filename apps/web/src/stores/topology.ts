import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import type {
  TopologyNode,
  TopologyEdge,
  TopologySummary,
  TopologySnapshot,
} from '@netforge/shared-types'
import { api } from '@/lib/api'

export const useTopologyStore = defineStore('topology', () => {
  const nodes = ref<TopologyNode[]>([])
  const edges = ref<TopologyEdge[]>([])
  const summary = ref<TopologySummary | null>(null)
  const snapshots = ref<TopologySnapshot[]>([])
  const selectedNodeId = ref<string | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  const lastSync = ref<string | null>(null)

  const selectedNode = computed(() =>
    nodes.value.find((n) => n.id === selectedNodeId.value) ?? null
  )

  function selectNode(id: string | null) {
    selectedNodeId.value = id
  }

  function clearTopology() {
    nodes.value = []
    edges.value = []
    summary.value = null
    selectedNodeId.value = null
    lastSync.value = null
    error.value = null
  }

  async function fetchTopology(firewallId: string) {
    clearTopology()
    loading.value = true
    try {
      const data = await api.topology.getTopology(firewallId)
      nodes.value = data.graph.nodes
      edges.value = data.graph.edges
      summary.value = data.summary
      lastSync.value = data.last_sync
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch topology'
    } finally {
      loading.value = false
    }
  }

  async function fetchSnapshots(firewallId: string) {
    try {
      snapshots.value = await api.topology.listSnapshots(firewallId)
    } catch {
      // silently fail for snapshots
    }
  }

  async function saveSnapshot(firewallId: string, label?: string) {
    const snapshot = await api.topology.saveSnapshot(firewallId, label)
    snapshots.value.unshift(snapshot)
    return snapshot
  }

  async function saveLayout(firewallId: string) {
    const positions: Record<string, { x: number; y: number }> = {}
    for (const node of nodes.value) {
      if (node.position) {
        positions[node.id] = node.position
      }
    }
    await api.topology.saveLayout(firewallId, positions)
  }

  function updateNodePosition(nodeId: string, x: number, y: number) {
    const node = nodes.value.find((n) => n.id === nodeId)
    if (node) {
      node.position = { x, y }
    }
  }

  return {
    nodes,
    edges,
    summary,
    snapshots,
    selectedNodeId,
    selectedNode,
    loading,
    error,
    lastSync,
    selectNode,
    fetchTopology,
    fetchSnapshots,
    saveSnapshot,
    saveLayout,
    updateNodePosition,
  }
})
