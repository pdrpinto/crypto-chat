import { useEffect, useRef, useState } from 'react'

interface ChatMessage {
  text: string
  at?: number
  from: 'me' | 'peer' | 'system'
  username?: string
  file_key?: string
}

interface ChatProps {
  messages: ChatMessage[]
  onSend: (text: string) => boolean
  onSendFile?: (file: File) => void
  onDownloadFile?: (fileKey: string, fileName: string) => void
  connectionStatus: 'connected' | 'disconnected'
}

import AttachButton from './AttachButton'

const Chat = ({ messages, onSend, onSendFile, onDownloadFile, connectionStatus }: ChatProps) => {
  const [input, setInput] = useState('')
  const listRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    listRef.current?.scrollTo({ top: listRef.current.scrollHeight, behavior: 'smooth' })
  }, [messages])

  const handleSend = () => {
    const text = input.trim()
    if (!text) return
    const ok = onSend(text)
    if (ok) setInput('')
  }

  return (
    <div className="card-metallic p-4 md:p-6">
      <div className="flex items-center justify-between mb-3">
        <h3 className="text-silver-light font-semibold">Chat</h3>
        <span className={`text-xs ${connectionStatus === 'connected' ? 'text-accent-green' : 'text-red-400'}`}>
          {connectionStatus === 'connected' ? 'Conectado' : 'Desconectado'}
        </span>
      </div>
      <div ref={listRef} className="h-[70vh] md:h-[70vh] overflow-y-auto bg-deep-black/40 border border-silver-dark rounded-lg p-3 space-y-2">
        {messages.length === 0 ? (
          <p className="text-silver-dark text-sm">Nenhuma mensagem ainda</p>
        ) : (
          messages.map((m, i) => {
            const when = m.at ? new Date(m.at) : new Date()
            const time = `${String(when.getHours()).padStart(2, '0')}:${String(when.getMinutes()).padStart(2, '0')}`
            const isMine = m.from === 'me'
            const isSystem = m.from === 'system'
            
            if (isSystem) {
              return (
                <div key={i} className="flex justify-center my-2">
                  <div className="px-3 py-1 rounded-full bg-accent-blue/20 border border-accent-blue/40 text-xs text-accent-blue">
                    {m.text}
                  </div>
                </div>
              )
            }
            
            return (
              <div key={i} className={`flex ${isMine ? 'justify-end' : 'justify-start'}`}>
                <div className={`max-w-[80%] px-3 py-2 rounded-lg border text-sm ${
                  isMine ? 'bg-metallic-gradient border-silver-dark text-silver-light' : 'bg-charcoal border-silver text-silver-light'
                }`}>
                  <div className="whitespace-pre-wrap break-words">{m.text}</div>
                  {m.file_key && (
                    <div className="mt-2">
                      <button
                        onClick={() => {
                          const fileName = m.text.replace('[arquivo] ', '')
                          onDownloadFile?.(m.file_key!, fileName)
                        }}
                        className="inline-flex items-center gap-2 px-3 py-1 bg-accent-blue/20 hover:bg-accent-blue/30 border border-accent-blue/40 rounded text-xs text-accent-blue transition-colors"
                      >
                        <svg className="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 10v6m0 0l-3-3m3 3l3-3M3 17V7a2 2 0 012-2h6l2 2h6a2 2 0 012 2v10a2 2 0 01-2 2H5a2 2 0 01-2-2z" />
                        </svg>
                        Baixar
                      </button>
                    </div>
                  )}
                  <div className="text-[10px] text-silver-dark mt-1 text-right">{time}</div>
                </div>
              </div>
            )
          })
        )}
      </div>
      <div className="mt-3 flex gap-2 items-center">
        {onSendFile && (
          <AttachButton onPick={(f) => onSendFile?.(f)} />
        )}
        <input
          className="input-metallic flex-1"
          placeholder="Digite uma mensagem..."
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleSend()}
        />
        <button className="btn-primary" onClick={handleSend}>
          Enviar
        </button>
      </div>
    </div>
  )
}

export default Chat


