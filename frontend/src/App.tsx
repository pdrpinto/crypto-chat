import { useEffect, useState } from 'react'
import MainInterface from './components/MainInterface'
import UsernameModal from './components/UsernameModal'
import Chat from './components/Chat'
import { AppState, UserAction } from './types'
import { useWebSocket } from './hooks/useWebSocket'
import { decryptAeadAesGcm, encryptAeadAesGcm } from './utils/crypto'
import { generateClientKeys, deriveAesKeyFromPeer } from './utils/keys'
import { readFileAsArrayBuffer, compressBytesPako, splitIntoChunks, encryptChunks, buildUploadPayload, parseManifestFromArrayBuffer, decryptManifestToCompressedBytes, inflateCompressedBytes, saveBytesAsFile } from './utils/file'

function App() {
  const [currentState, setCurrentState] = useState<AppState>('main')
  const [showUsernameModal, setShowUsernameModal] = useState(false)
  const [pendingAction, setPendingAction] = useState<UserAction | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [roomSeed, setRoomSeed] = useState<string | null>(null)
  const [wsUrl, setWsUrl] = useState<string | null>(null)
  const [pendingWsPayload, setPendingWsPayload] = useState<any | null>(null)
  const [clientKeys] = useState(() => generateClientKeys())
  const [aeadKey, setAeadKey] = useState<CryptoKey | null>(null)
  const [usernameLocal, setUsernameLocal] = useState<string>('')

  const { isConnected, sendRaw, disconnect, connect } = useWebSocket(
    wsUrl,
    {
      autoReconnect: false,
      onMessage: (message: any) => {
        console.log('WebSocket message received:', message)
        if (message?.type === 'created' && message?.seed) {
          setRoomSeed(message.seed)
          setCurrentState('in-chat')
          setIsLoading(false)
        }
        if (message?.type === 'queued') {
          setCurrentState('joining-queue')
          setIsLoading(false)
        }
        if (message?.type === 'text' && typeof message?.data === 'string') {
          // logs de texto simples vindos do servidor
          console.log('WS text:', message.data)
        }
        if (message?.type === 'peer_key' && typeof message?.peer_pub === 'string') {
          console.log('Recebida peer_key, derivando aeadKey...', message.peer_pub)
          // Deriva a chave AES-GCM local usando X25519
          deriveAesKeyFromPeer(message.peer_pub, clientKeys.privateKey)
            .then((key) => {
              console.log('aeadKey derivada com sucesso')
              setAeadKey(key)
            })
            .catch((err) => {
              console.error('Falha ao derivar chave AES local:', err)
            })
        }
        if (
          message?.type === 'peer_key' ||
          message?.type === 'joined' ||
          message?.type === 'ready' ||
          message?.type === 'matched'
        ) {
          setCurrentState('in-chat')
          setIsLoading(false)
        }
        if (message?.type === 'enc' && typeof message?.nonce === 'string' && typeof message?.data === 'string') {
          console.log('Recebida mensagem enc:', message)
          // tentar decifrar payload
          if (aeadKey) {
            console.log('Tentando decifrar com aeadKey disponível')
            decryptAeadAesGcm(aeadKey, message.nonce, message.data)
              .then((plain) => {
                console.log('Mensagem decifrada:', plain)
                try {
                  const parsed = JSON.parse(plain)
                  if (parsed?.type === 'chat') {
                    console.log('Adicionando mensagem de chat do peer:', parsed)
                    setChatMessages((prev) => [...prev, { text: parsed.text, at: parsed.at, from: 'peer', username: parsed.username, file_key: parsed.file_key }])
                  }
                } catch {
                  console.log('Adicionando texto plano do peer:', plain)
                  setChatMessages((prev) => [...prev, { text: plain, at: Date.now(), from: 'peer' }])
                }
              })
              .catch((err) => {
                console.error('Falha ao decifrar mensagem enc:', err)
              })
          } else {
            console.warn('aeadKey não disponível para decifrar mensagem')
          }
        }
        if (message?.type === 'user_joined' && typeof message?.message === 'string') {
          console.log('Usuário entrou na sala:', message)
          setChatMessages((prev) => [...prev, { 
            text: message.message, 
            at: Date.now(), 
            from: 'system' as 'me' | 'peer',
            username: 'Sistema'
          }])
        }
        if (message?.type === 'error') {
          setError(message?.message || 'Erro no servidor')
          setIsLoading(false)
          setCurrentState('main')
        }
        // Fallback: se estamos aguardando entrar em sala e recebemos algum JSON sem erro,
        // consideramos como sucesso de entrada, para não travar em loading
        if (!message?.type && currentState === 'joining-room') {
          setCurrentState('in-chat')
          setIsLoading(false)
        }
      },
      onOpen: () => {
        console.log('WebSocket connected')
        if (pendingWsPayload) {
          sendRaw(pendingWsPayload)
          setPendingWsPayload(null)
        }
      },
      onClose: () => {
        console.log('WebSocket disconnected')
        setShowEndedModal(true)
      },
    }
  )

  // Garante que o payload seja enviado assim que a conexão abrir,
  // independente do timing do onOpen/pendingWsPayload
  useEffect(() => {
    if (isConnected && pendingWsPayload) {
      console.log('Enviando payload pendente via WS...', pendingWsPayload)
      sendRaw(pendingWsPayload)
      setPendingWsPayload(null)
    }
  }, [isConnected, pendingWsPayload, sendRaw])

  const [chatMessages, setChatMessages] = useState<{ text: string; at?: number; from: 'me' | 'peer' | 'system'; username?: string; file_key?: string }[]>([])
  const [uploadProgress, setUploadProgress] = useState<number>(0)
  const [downloadProgress, setDownloadProgress] = useState<number>(0)
  const [showEndedModal, setShowEndedModal] = useState(false)

  const handleAction = (action: UserAction) => {
    setPendingAction(action)
    setShowUsernameModal(true)
  }

  const handleUsernameSubmit = async (username: string) => {
    setShowUsernameModal(false)
    setError(null)
    setUsernameLocal(username)
    
    if (!pendingAction) return
    
    setIsLoading(true)
    
    try {
      const startWs = (targetUrl: string, payload: any) => {
        setPendingWsPayload(payload)
        if (wsUrl !== targetUrl) {
          // fecha conexão anterior antes de abrir uma nova
          disconnect()
          setWsUrl(targetUrl)
        } else if (isConnected) {
          sendRaw(payload)
        } else {
          connect()
        }
      }

      switch (pendingAction.type) {
        case 'creating-room': {
          console.log('Criando sala via WebSocket...')
          setCurrentState('creating-room')
          startWs('/invite', {
            action: 'create',
            username,
            public_key: clientKeys.publicKey,
          })
          break
        }
        case 'joining-room': {
          if (!pendingAction.roomId) {
            setError('Código da sala não fornecido')
            setCurrentState('main')
            setIsLoading(false)
            break
          }
          console.log(`Entrando na sala via WebSocket: ${pendingAction.roomId}`)
          setCurrentState('joining-room')
          startWs('/invite', {
            action: 'join',
            username,
            seed: pendingAction.roomId,
            public_key: clientKeys.publicKey,
          })
          break
        }
        case 'joining-queue': {
          console.log('Entrando na fila via WebSocket...')
          setCurrentState('joining-queue')
          startWs('/queue', {
            username,
            public_key: clientKeys.publicKey,
          })
          break
        }
        default:
          setCurrentState('main')
          setIsLoading(false)
      }
    } catch (err) {
      console.error('Erro na operação:', err)
      setError('Erro de conexão com o servidor')
      setCurrentState('main')
      setIsLoading(false)
    } finally {
      setPendingAction(null)
    }
  }

  const handleBack = () => {
    disconnect()
    setCurrentState('main')
    setError(null)
    setRoomSeed(null)
    setWsUrl(null)
    setPendingWsPayload(null)
    setShowEndedModal(false)
  }

  return (
    <div className="min-h-screen bg-deep-black">
      <div className="container mx-auto px-4 py-8">
        {currentState === 'main' && (
          <MainInterface onAction={handleAction} />
        )}
        
        {currentState !== 'main' && (
          <div className="max-w-2xl mx-auto">
            <button
              type="button"
              onClick={handleBack}
              className={`btn-secondary mb-6 ${isLoading ? 'opacity-60 cursor-not-allowed' : ''}`}
              disabled={isLoading}
            >
              ← Voltar
            </button>
            
            <div className="card-metallic p-8 text-center">
              {showEndedModal && (
                <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50">
                  <div className="card-metallic p-8 max-w-sm w-full text-center">
                    <h2 className="text-2xl font-semibold text-silver mb-4">Sua conversa foi finalizada</h2>
                    <button className="btn-primary w-full" onClick={handleBack}>← Voltar ao menu</button>
                  </div>
                </div>
              )}
              {error ? (
                <div>
                  <h2 className="text-2xl font-semibold text-red-400 mb-4">
                    Erro
                  </h2>
                  <p className="text-silver mb-4">{error}</p>
                  <button
                    onClick={() => setError(null)}
                    className="btn-primary"
                  >
                    Tentar Novamente
                  </button>
                </div>
              ) : isLoading ? (
                <div>
                  <div className="animate-spin w-8 h-8 border-2 border-silver border-t-transparent rounded-full mx-auto mb-4"></div>
                  <h2 className="text-2xl font-semibold text-silver-light mb-4">
                    {currentState === 'creating-room' && 'Criando Sala...'}
                    {currentState === 'joining-room' && 'Entrando na Sala...'}
                    {currentState === 'joining-queue' && 'Entrando na Fila...'}
                  </h2>
                  <p className="text-silver">
                    Conectando com o servidor...
                  </p>
                </div>
              ) : (
                <div>
                  <h2 className="text-2xl font-semibold text-silver-light mb-4">
                    {currentState === 'joining-queue' && 'Na Fila de Espera'}
                    {currentState === 'in-chat' && (roomSeed ? 'Sala criada' : 'Conectado')}
                  </h2>
                  
                  {currentState === 'in-chat' && (
                    <div>
                      <p className="text-silver mb-4">
                        {isConnected ? '🟢' : '🔴'}
                      </p>
                      {roomSeed && (
                        <div className="mt-4 text-left">
                          <label className="block text-silver mb-2">Código da sala</label>
                          <div className="flex items-stretch gap-2">
                            <input
                              className="input-metallic flex-1 select-all"
                              value={roomSeed}
                              readOnly
                              onFocus={(e) => e.currentTarget.select()}
                            />
                            <button
                              type="button"
                              className="btn-primary"
                              onClick={async () => {
                                try {
                                  await navigator.clipboard.writeText(roomSeed)
                                } catch {
                                  // fallback
                                  const temp = document.createElement('textarea')
                                  temp.value = roomSeed
                                  document.body.appendChild(temp)
                                  temp.select()
                                  document.execCommand('copy')
                                  document.body.removeChild(temp)
                                }
                              }}
                            >
                              Copiar
                            </button>
                          </div>
                          <p className="text-silver-dark text-sm mt-2">
                            Compartilhe este código para outra pessoa entrar
                          </p>
                        </div>
                      )}
                      <div className="mt-6">
                        <Chat
                          messages={chatMessages}
                          connectionStatus={isConnected ? 'connected' : 'disconnected'}
                          onDownloadFile={async (fileKey, fileName) => {
                            if (!aeadKey) return
                            try {
                              setDownloadProgress(0)
                              const response = await fetch(`${(import.meta as any).env?.VITE_BACKEND_ORIGIN || 'http://localhost:8080'}/download_enc?key=${encodeURIComponent(fileKey)}`)
                              if (!response.ok) throw new Error('Arquivo não encontrado')
                              const encryptedData = await response.arrayBuffer()
                              setDownloadProgress(50)
                              
                              // Parse do manifesto e decrypt dos chunks
                              const manifest = await parseManifestFromArrayBuffer(encryptedData)
                              const compressedBytes = await decryptManifestToCompressedBytes(aeadKey, manifest, (p) => setDownloadProgress(50 + p * 0.4))
                              const originalBytes = await inflateCompressedBytes(compressedBytes)
                              setDownloadProgress(95)
                              
                              // Download via blob
                              saveBytesAsFile(originalBytes, fileName, 'application/octet-stream')
                              setDownloadProgress(100)
                              setTimeout(() => setDownloadProgress(0), 2000)
                            } catch (err) {
                              console.error('Erro ao baixar arquivo:', err)
                              setDownloadProgress(0)
                            }
                          }}
                          onSend={(text) => {
                            if (!aeadKey) {
                              console.warn('aeadKey não disponível para enviar mensagem')
                              return false
                            }
                            const payload = JSON.stringify({ type: 'chat', text, at: Date.now(), username: usernameLocal })
                            console.log('Enviando mensagem cifrada:', payload)
                            encryptAeadAesGcm(aeadKey, payload)
                              .then(({ nonceB64, dataB64 }) => {
                                const encMsg = { type: 'enc', nonce: nonceB64, data: dataB64 }
                                console.log('Enviando frame enc via WS:', encMsg)
                                sendRaw(encMsg)
                              })
                              .catch((err) => {
                                console.error('Falha ao cifrar mensagem:', err)
                                return false
                              })
                            setChatMessages((prev) => [...prev, { text, at: Date.now(), from: 'me', username: usernameLocal }])
                            return true
                          }}
                          onSendFile={async (file) => {
                            if (!aeadKey) return
                            // 1) Ler e comprimir
                            const buf = await readFileAsArrayBuffer(file)
                            const bytes = new Uint8Array(buf)
                            const deflated = await compressBytesPako(bytes)
                            // 2) Chunking e cifragem
                            const chunks = splitIntoChunks(deflated)
                            setUploadProgress(0)
                            const metas = await encryptChunks(aeadKey, chunks, (p) => setUploadProgress(p))
                            // 3) Manifesto cifrado por chunk, upload único
                            const payload = buildUploadPayload(metas, file.name, file.type || 'application/octet-stream')
                            const fileKey = `enc:${Date.now()}:${Math.random().toString(36).slice(2)}`
                            await fetch(`${(import.meta as any).env?.VITE_BACKEND_ORIGIN || 'http://localhost:8080'}/upload_enc?key=${encodeURIComponent(fileKey)}`, {
                              method: 'POST',
                              body: payload,
                            })
                            setUploadProgress(100)
                            // 4) Compartilhar o file_key no chat (cifrado)
                            const share = JSON.stringify({ type: 'chat', text: `[arquivo] ${file.name}`, at: Date.now(), file_key: fileKey, username: usernameLocal })
                            const { nonceB64, dataB64 } = await encryptAeadAesGcm(aeadKey, share)
                            sendRaw({ type: 'enc', nonce: nonceB64, data: dataB64 })
                            setChatMessages((prev) => [...prev, { text: `[arquivo] ${file.name}`, at: Date.now(), from: 'me', username: usernameLocal, file_key: fileKey }])
                          }}
                        />
                        {uploadProgress > 0 && uploadProgress < 100 && (
                          <div className="mt-3 text-left">
                            <div className="text-silver-dark text-xs mb-1">Enviando arquivo... {uploadProgress}%</div>
                          </div>
                        )}
                        {downloadProgress > 0 && downloadProgress < 100 && (
                          <div className="mt-3 text-left">
                            <div className="text-silver-dark text-xs mb-1">Baixando arquivo... {downloadProgress}%</div>
                          </div>
                        )}
                      </div>
                    </div>
                  )}
                  
                  {currentState === 'joining-queue' && (
                    <div>
                      <p className="text-silver mb-4">
                        Aguardando outro usuário se conectar...
                      </p>
                      <div className="animate-pulse text-silver-dark text-sm">
                        Você será notificado quando encontrarmos uma sala
                      </div>
                    </div>
                  )}
                </div>
              )}
            </div>
          </div>
        )}
      </div>
      
      {showUsernameModal && (
        <UsernameModal
          onSubmit={handleUsernameSubmit}
          onClose={() => setShowUsernameModal(false)}
        />
      )}
    </div>
  )
}

export default App
