import type { TopologyNode, TopologyEdge, NodeType } from '@netforge/shared-types'

export interface RenderOptions {
  showLabels: boolean
  showMetrics: boolean
  animateLayout: boolean
  layoutAlgorithm: LayoutAlgorithm
}

export type LayoutAlgorithm = 'force' | 'hierarchical' | 'circular' | 'grid'

export const defaultRenderOptions: RenderOptions = {
  showLabels: true,
  showMetrics: true,
  animateLayout: true,
  layoutAlgorithm: 'force',
}

export const nodeTypeConfig: Record<NodeType, { color: string; shape: string; size: number }> = {
  firewall: { color: '#ef4444', shape: 'diamond', size: 50 },
  interface: { color: '#3b82f6', shape: 'ellipse', size: 40 },
  vlan: { color: '#a855f7', shape: 'round-tag', size: 35 },
  device: { color: '#22c55e', shape: 'ellipse', size: 30 },
  gateway: { color: '#6b7280', shape: 'ellipse', size: 45 },
  vpn: { color: '#14b8a6', shape: 'round-rectangle', size: 40 },
}

export function getCytoscapeLayout(algorithm: LayoutAlgorithm) {
  switch (algorithm) {
    case 'hierarchical':
      return {
        name: 'breadthfirst',
        directed: true,
        spacingFactor: 1.5,
        animate: true,
        animationDuration: 500,
      }
    case 'circular':
      return {
        name: 'circle',
        animate: true,
        animationDuration: 500,
        spacingFactor: 1.2,
      }
    case 'grid':
      return {
        name: 'grid',
        animate: true,
        animationDuration: 500,
        condense: true,
      }
    case 'force':
    default:
      return {
        name: 'cose',
        animate: true,
        animationDuration: 500,
        nodeRepulsion: () => 8000,
        idealEdgeLength: () => 120,
        gravity: 0.25,
      }
  }
}

export function groupNodesByType(nodes: TopologyNode[]): Map<NodeType, TopologyNode[]> {
  const groups = new Map<NodeType, TopologyNode[]>()
  for (const node of nodes) {
    const existing = groups.get(node.type) || []
    existing.push(node)
    groups.set(node.type, existing)
  }
  return groups
}

export function findConnectedNodes(
  nodeId: string,
  edges: TopologyEdge[]
): string[] {
  const connected: string[] = []
  for (const edge of edges) {
    if (edge.source === nodeId) connected.push(edge.target)
    if (edge.target === nodeId) connected.push(edge.source)
  }
  return connected
}
