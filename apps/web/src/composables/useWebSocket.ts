import { ref, onMounted, onUnmounted, watch } from 'vue'
import { WebSocketClient } from '@netforge/api-client'

export function useWebSocket(url: () => string | null) {
  const connected = ref(false)
  let client: WebSocketClient | null = null

  function connect(wsUrl: string) {
    disconnect()
    client = new WebSocketClient(wsUrl)
    client.on('open', () => { connected.value = true })
    client.on('close', () => { connected.value = false })
    client.connect()
  }

  function disconnect() {
    client?.disconnect()
    client = null
    connected.value = false
  }

  function on(event: string, handler: (data: unknown) => void) {
    client?.on(event, handler)
  }

  function off(event: string, handler: (data: unknown) => void) {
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
