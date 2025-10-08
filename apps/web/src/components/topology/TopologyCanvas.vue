<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import type { TopologyNode, TopologyEdge } from '@netforge/shared-types'
import cytoscape, { type Core } from 'cytoscape'

const props = defineProps<{
  nodes: TopologyNode[]
  edges: TopologyEdge[]
}>()

const emit = defineEmits<{
  'node-select': [id: string | null]
}>()

const containerRef = ref<HTMLDivElement>()
let cy: Core | null = null

const nodeColors: Record<string, string> = {
  firewall: '#ef4444',
  interface: '#3b82f6',
  vlan: '#a855f7',
  device: '#22c55e',
  gateway: '#6b7280',
  vpn: '#14b8a6',
}

function buildElements() {
  const elements: cytoscape.ElementDefinition[] = []

  for (const node of props.nodes) {
    elements.push({
      data: {
        id: node.id,
        label: node.label,
        nodeType: node.type,
        ...node.data,
      },
      position: node.position || undefined,
    })
  }

  for (const edge of props.edges) {
    elements.push({
      data: {
        id: `${edge.source}-${edge.target}`,
        source: edge.source,
        target: edge.target,
        edgeType: edge.type,
        label: edge.label || '',
      },
    })
  }

  return elements
}

function initCytoscape() {
  if (!containerRef.value) return

  cy = cytoscape({
    container: containerRef.value,
    elements: buildElements(),
    style: [
      {
        selector: 'node',
        style: {
          label: 'data(label)',
          'text-valign': 'bottom',
          'text-halign': 'center',
          'font-size': '11px',
          color: '#e2e8f0',
          'text-margin-y': 8,
          'background-color': (ele: cytoscape.NodeSingular) => nodeColors[ele.data('nodeType')] || '#6b7280',
          width: 40,
          height: 40,
          'border-width': 2,
          'border-color': '#1e293b',
        },
      },
      {
        selector: 'node[nodeType="firewall"]',
        style: { shape: 'diamond', width: 50, height: 50 },
      },
      {
        selector: 'node[nodeType="gateway"]',
        style: { shape: 'round-rectangle', width: 45, height: 35 },
      },
      {
        selector: 'node[nodeType="vpn"]',
        style: { shape: 'round-rectangle', width: 40, height: 30 },
      },
      {
        selector: 'node[nodeType="vlan"]',
        style: { shape: 'tag', width: 35, height: 35 },
      },
      {
        selector: 'node[nodeType="device"]',
        style: { width: 30, height: 30 },
      },
      {
        selector: 'edge',
        style: {
          width: 2,
          'line-color': '#475569',
          'target-arrow-color': '#475569',
          'target-arrow-shape': 'triangle',
          'curve-style': 'bezier',
          'arrow-scale': 0.8,
        },
      },
      {
        selector: 'edge[edgeType="tunnel"]',
        style: {
          'line-style': 'dashed',
          'line-color': '#14b8a6',
          'target-arrow-color': '#14b8a6',
        },
      },
      {
        selector: 'edge[edgeType="vlan_trunk"]',
        style: {
          'line-color': '#a855f7',
          'target-arrow-color': '#a855f7',
        },
      },
      {
        selector: ':selected',
        style: {
          'border-width': 3,
          'border-color': '#3b82f6',
          'overlay-opacity': 0.1,
          'overlay-color': '#3b82f6',
        },
      },
    ],
    layout: {
      name: 'cose',
      animate: true,
      animationDuration: 500,
      nodeRepulsion: () => 8000,
      idealEdgeLength: () => 120,
      gravity: 0.25,
    },
    minZoom: 0.2,
    maxZoom: 3,
    wheelSensitivity: 0.3,
  })

  cy.on('tap', 'node', (evt) => {
    emit('node-select', evt.target.id())
  })

  cy.on('tap', (evt) => {
    if (evt.target === cy) {
      emit('node-select', null)
    }
  })

  cy.on('dragfree', 'node', (evt) => {
    const node = evt.target
    const pos = node.position()
    // positions are tracked for layout saving
    const topoNode = props.nodes.find((n) => n.id === node.id())
    if (topoNode) {
      topoNode.position = { x: pos.x, y: pos.y }
    }
  })
}

watch(
  () => [props.nodes, props.edges],
  () => {
    if (cy) {
      cy.elements().remove()
      cy.add(buildElements())
      cy.layout({ name: 'cose', animate: true, animationDuration: 500 }).run()
    }
  },
  { deep: true }
)

onMounted(initCytoscape)

onUnmounted(() => {
  cy?.destroy()
  cy = null
})

defineExpose({
  fit: () => cy?.fit(),
  zoomIn: () => cy?.zoom(cy.zoom() * 1.2),
  zoomOut: () => cy?.zoom(cy.zoom() / 1.2),
  getContainer: () => containerRef.value,
})
</script>

<template>
  <div ref="containerRef" class="h-full w-full rounded-lg border border-surface-800 bg-surface-950" />
</template>
