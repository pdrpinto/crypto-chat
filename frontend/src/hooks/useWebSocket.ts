import { useEffect, useRef, useState, useCallback } from 'react'
import { getBackendWsUrl } from '../utils/ws'

interface UseWebSocketOptions {
  onMessage?: (message: any) => void
  onOpen?: () => void
  onClose?: () => void
  onError?: (error: Event) => void
  autoReconnect?: boolean
  reconnectInterval?: number
}

export const useWebSocket = (url: string | null, options: UseWebSocketOptions = {}) => {
  const {
    onMessage,
    onOpen,
    onClose,
    onError,
    autoReconnect = true,
    reconnectInterval = 3000,
  } = options

  const [isConnected, setIsConnected] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const reconnectAttemptsRef = useRef(0)
  const maxReconnectAttempts = 5

  // Armazena callbacks atuais para evitar recriar handlers/efeitos
  const callbacksRef = useRef({ onMessage, onOpen, onClose, onError })
  useEffect(() => {
    callbacksRef.current = { onMessage, onOpen, onClose, onError }
  }, [onMessage, onOpen, onClose, onError])

  // Guarda metadados da sessão para webhook
  const sessionInfoRef = useRef<{ session_id?: string; room_id?: string; player_a?: string; player_b?: string }>({})

  const openSocket = useCallback(() => {
    if (!url) return
    if (wsRef.current && (wsRef.current.readyState === WebSocket.OPEN || wsRef.current.readyState === WebSocket.CONNECTING)) {
      return
    }

    try {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      let wsUrl: string
      if (url.startsWith('ws') || url.startsWith('wss')) {
        wsUrl = url
      } else if (url.startsWith('/')) {
        // Usa backend direto quando o caminho é relativo
        wsUrl = getBackendWsUrl(url)
      } else {
        wsUrl = `${protocol}//${window.location.host}/${url}`
      }

      const socket = new WebSocket(wsUrl)
      wsRef.current = socket

      socket.onopen = () => {
        setIsConnected(true)
        setError(null)
        reconnectAttemptsRef.current = 0
        callbacksRef.current.onOpen?.()
      }

      socket.onmessage = (event) => {
        try {
          if (typeof event.data === 'string') {
            // Alguns endpoints podem enviar strings simples (ex.: 'ping')
            try {
              const parsed = JSON.parse(event.data)
              // captura session_info para webhook de disconnect
              if (parsed && parsed.type === 'session_info') {
                sessionInfoRef.current = {
                  session_id: parsed.session_id,
                  room_id: parsed.room_id,
                  player_a: parsed.player_a,
                  player_b: parsed.player_b,
                }
              }
              callbacksRef.current.onMessage?.(parsed)
            } catch {
              const text = event.data as string
              if (text === 'ping') {
                // Backend espera resposta textual 'pong'
                try { socket.send('pong') } catch (e) { /* noop */ }
                return
              }
              if (text === 'pong') return
              callbacksRef.current.onMessage?.({ type: 'text', data: text })
            }
          } else {
            // Blob/ArrayBuffer: tentar decodificar como texto UTF-8 e JSON
            const data: any = event.data
            if (data && typeof data.arrayBuffer === 'function') {
              data.arrayBuffer().then((buf: ArrayBuffer) => {
                try {
                  const decoder = new TextDecoder()
                  const text = decoder.decode(new Uint8Array(buf))
                  try {
                    const parsed = JSON.parse(text)
                    callbacksRef.current.onMessage?.(parsed)
                  } catch {
                    callbacksRef.current.onMessage?.({ type: 'binary-text', data: text })
                  }
                } catch (e) {
                  callbacksRef.current.onMessage?.({ type: 'binary', data: buf })
                }
              }).catch(() => {
                callbacksRef.current.onMessage?.({ type: 'binary', data })
              })
            } else {
              callbacksRef.current.onMessage?.({ type: 'binary', data })
            }
          }
        } catch (err) {
          console.error('Failed to handle WebSocket message:', err)
        }
      }

      socket.onclose = () => {
        setIsConnected(false)
        try {
          const info = sessionInfoRef.current
          const playerId = (info as any).self_player || info.player_a || info.player_b
          if (playerId) {
            const origin = (import.meta as any).env?.VITE_BACKEND_ORIGIN || 'http://localhost:8080'
            const url = `${origin}/webhook/disconnect`
            const body = JSON.stringify({ player_id: playerId, session_id: info.session_id, room_id: info.room_id })
            if (navigator.sendBeacon) {
              const blob = new Blob([body], { type: 'application/json' })
              navigator.sendBeacon(url, blob)
            } else {
              fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body }).catch(() => {})
            }
          }
        } catch {}
        callbacksRef.current.onClose?.()

        if (autoReconnect && reconnectAttemptsRef.current < maxReconnectAttempts) {
          reconnectAttemptsRef.current++
          reconnectTimeoutRef.current = setTimeout(openSocket, reconnectInterval)
        }
      }

      socket.onerror = (event) => {
        setError('Erro na conexão WebSocket')
        callbacksRef.current.onError?.(event)
      }
    } catch (err) {
      setError('Falha ao conectar WebSocket')
      console.error('WebSocket connection error:', err)
    }
  }, [url, autoReconnect, reconnectInterval])

  const disconnect = useCallback(() => {
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current)
      reconnectTimeoutRef.current = null
    }

    if (wsRef.current) {
      try {
        // Ajuda a acionar onclose e o webhook
        wsRef.current.close()
      } catch {}
      wsRef.current = null
    }
    
    setIsConnected(false)
    reconnectAttemptsRef.current = 0
  }, [])

  const sendMessage = useCallback((message: any) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message))
      return true
    }
    return false
  }, [])

  const sendRaw = useCallback((raw: any) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(raw))
      return true
    }
    return false
  }, [])

  const sendText = useCallback((text: string) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(text)
      return true
    }
    return false
  }, [])

  const sendBinary = useCallback((data: ArrayBuffer | Uint8Array | Blob) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(data as any)
      return true
    }
    return false
  }, [])

  useEffect(() => {
    if (url) {
      openSocket()
    }
    return () => {
      // Fecha apenas quando desmontar ou quando url mudar
      if (wsRef.current) {
        try {
          wsRef.current.close()
        } catch {}
        wsRef.current = null
      }
      // Envia webhook também em unload/desmontagem
      try {
        const info = sessionInfoRef.current
        const playerId = (info.player_a || info.player_b) as string | undefined
        if (playerId) {
          const origin = (import.meta as any).env?.VITE_BACKEND_ORIGIN || 'http://localhost:8080'
          const u = `${origin}/webhook/disconnect`
          const payload = JSON.stringify({ player_id: playerId, session_id: info.session_id, room_id: info.room_id })
          if (navigator.sendBeacon) {
            navigator.sendBeacon(u, new Blob([payload], { type: 'application/json' }))
          } else {
            fetch(u, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: payload }).catch(() => {})
          }
        }
      } catch {}
      setIsConnected(false)
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current)
        reconnectTimeoutRef.current = null
      }
    }
  }, [url, openSocket])

  return {
    isConnected,
    error,
    sendMessage,
    sendRaw,
    sendText,
    sendBinary,
    connect: openSocket,
    disconnect,
  }
}
