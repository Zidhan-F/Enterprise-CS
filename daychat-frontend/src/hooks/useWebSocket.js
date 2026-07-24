import { useCallback, useEffect, useRef, useState } from 'react'

// Build a ws:// (or wss://) URL from the current page origin + a path, so it
// works through the Vite proxy (/ws -> ws://localhost:8080/ws) and in prod.
function buildWsUrl(path, params = {}) {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  // Include the auth token so the backend can validate it.
  const token = localStorage.getItem('daychat_token') || ''
  const allParams = { ...params, ...(token ? { token } : {}) }
  const query = new URLSearchParams(
    Object.fromEntries(Object.entries(allParams).filter(([, v]) => v != null && v !== ''))
  ).toString()
  return `${proto}//${window.location.host}${path}${query ? `?${query}` : ''}`
}

/**
 * useWebSocket — manages a single websocket connection to the DAYChat backend.
 *
 * @param {Object}   opts
 * @param {boolean}  opts.enabled          Whether to connect (e.g. after a conversation exists).
 * @param {string}   opts.role             "customer" | "agent".
 * @param {string}   [opts.conversationId] Conversation to attach to (required for agent).
 * @param {string}   [opts.agentId]        Agent id (agent role only).
 * @param {Function} [opts.onMessage]      Called with each parsed WSMessage {type, conversationId, payload}.
 *
 * @returns {{ status: string, sendMessage: Function, reconnect: Function }}
 *   status is one of: "idle" | "connecting" | "open" | "closed".
 */
export function useWebSocket({ enabled, role, conversationId, agentId, onMessage } = {}) {
  const [status, setStatus] = useState('idle')
  const wsRef = useRef(null)
  const reconnectTimer = useRef(null)
  const attemptsRef = useRef(0)
  const shouldRunRef = useRef(false)

  // Keep the latest onMessage without forcing reconnects.
  const onMessageRef = useRef(onMessage)
  useEffect(() => {
    onMessageRef.current = onMessage
  }, [onMessage])

  const clearReconnect = () => {
    if (reconnectTimer.current) {
      clearTimeout(reconnectTimer.current)
      reconnectTimer.current = null
    }
  }

  const connect = useCallback(() => {
    if (!shouldRunRef.current) return

    // For the agent role a conversationId is mandatory.
    if (role === 'agent' && !conversationId) return

    setStatus('connecting')

    // Customers connect with just the role; the conversation is attached via the
    // init frame. Agents pass conversationId as a query param too.
    const params = { role }
    if (role === 'agent' && conversationId) params.conversationId = conversationId

    const url = buildWsUrl('/ws', params)
    let ws
    try {
      ws = new WebSocket(url)
    } catch (err) {
      setStatus('closed')
      scheduleReconnect()
      return
    }
    wsRef.current = ws

    ws.onopen = () => {
      attemptsRef.current = 0
      setStatus('open')
      // Send the init frame so the backend attaches us to the right conversation.
      const initPayload = { role }
      if (conversationId) initPayload.conversationId = conversationId
      if (agentId) initPayload.agentId = agentId
      try {
        ws.send(JSON.stringify({ type: 'init', payload: initPayload }))
      } catch {
        /* ignore send errors on a just-opened socket */
      }
    }

    ws.onmessage = (event) => {
      let frame
      try {
        frame = JSON.parse(event.data)
      } catch {
        return
      }
      if (onMessageRef.current) onMessageRef.current(frame)
    }

    ws.onclose = () => {
      setStatus('closed')
      wsRef.current = null
      scheduleReconnect()
    }

    ws.onerror = () => {
      // Let onclose handle reconnection; just close if still open.
      try {
        ws.close()
      } catch {
        /* noop */
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [role, conversationId, agentId])

  const scheduleReconnect = useCallback(() => {
    if (!shouldRunRef.current) return
    clearReconnect()
    attemptsRef.current += 1
    const delay = Math.min(1000 * 2 ** attemptsRef.current, 15000) // exp backoff, cap 15s
    reconnectTimer.current = setTimeout(() => {
      connect()
    }, delay)
  }, [connect])

  const reconnect = useCallback(() => {
    attemptsRef.current = 0
    clearReconnect()
    if (wsRef.current) {
      try {
        wsRef.current.close()
      } catch {
        /* noop */
      }
    }
    connect()
  }, [connect])

  const sendMessage = useCallback((frame) => {
    const ws = wsRef.current
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(typeof frame === 'string' ? frame : JSON.stringify(frame))
      return true
    }
    return false
  }, [])

  useEffect(() => {
    shouldRunRef.current = Boolean(enabled)

    if (!enabled) {
      setStatus('idle')
      return undefined
    }

    connect()

    return () => {
      shouldRunRef.current = false
      clearReconnect()
      if (wsRef.current) {
        try {
          wsRef.current.onclose = null // prevent reconnect on unmount
          wsRef.current.close()
        } catch {
          /* noop */
        }
        wsRef.current = null
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enabled, connect])

  return { status, sendMessage, reconnect }
}

export default useWebSocket
