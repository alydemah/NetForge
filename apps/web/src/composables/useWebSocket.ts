import { ref, onMounted, onUnmounted, watch } from 'vue'
import { WebSocketClient } from '@netforge/api-client'

export function useWebSocket(url: () => string | null) {
  const connected = ref(false)
  let client: WebSocketClient | null = null
  const pendingHandlers: Array<{ event: string; handler: (data: unknown) => void }> = []

  function connect(wsUrl: string) {
    disconnect()
    client = new WebSocketClient(wsUrl)

    // Re-register any handlers that were added before connect
    for (const { event, handler } of pendingHandlers) {
      client.on(event, handler)
    }

    client.connect()
    connected.value = true
  }

  function disconnect() {
    client?.disconnect()
    client = null
    connected.value = false
  }

  function on(event: string, handler: (data: unknown) => void) {
    pendingHandlers.push({ event, handler })
    client?.on(event, handler)
  }

  function off(event: string, handler: (data: unknown) => void) {
    const idx = pendingHandlers.findIndex(
      (h) => h.event === event && h.handler === handler
    )
    if (idx !== -1) pendingHandlers.splice(idx, 1)
    client?.off(event, handler)
  }

  watch(url, (newUrl) => {
    if (newUrl) {
      connect(newUrl)
    } else {
      disconnect()
    }
  })

  onMounted(() => {
    const wsUrl = url()
    if (wsUrl) connect(wsUrl)
  })

  onUnmounted(() => {
    disconnect()
  })

  return { connected, on, off, disconnect }
}
