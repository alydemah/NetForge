export type { LayoutAlgorithm, RenderOptions } from '@/lib/topology-renderer'

export interface AppNotification {
  id: string
  type: 'success' | 'error' | 'warning' | 'info'
  message: string
  duration?: number
}
