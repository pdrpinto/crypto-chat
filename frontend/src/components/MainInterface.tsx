import { useState } from 'react'

interface MainInterfaceProps {
  onAction: (action: { type: 'main' | 'joining-room' | 'creating-room' | 'joining-queue', roomId?: string }) => void
}

const MainInterface = ({ onAction }: MainInterfaceProps) => {
  const [roomId, setRoomId] = useState('')

  const handleCreateRoom = () => {
    onAction({ type: 'creating-room' })
  }

  const handleJoinRoom = () => {
    if (roomId.trim()) {
      onAction({ type: 'joining-room', roomId: roomId.trim() })
    }
  }

  const handleJoinQueue = () => {
    onAction({ type: 'joining-queue' })
  }

  return (
    <div className="min-h-screen flex items-center justify-center px-4">
      <div className="w-full max-w-lg">
        {/* Header */}
        <div className="text-center mb-12">
          <h1 className="text-4xl md:text-5xl font-bold text-silver-light mb-4">
            Crypto Chat
          </h1>
          <p className="text-lg text-silver max-w-md mx-auto leading-relaxed">
            Comunicação segura e criptografada em tempo real. 
            Conecte-se com privacidade total.
          </p>
        </div>

        {/* Main Actions Card */}
        <div className="card-metallic p-8 mb-8">
          <h2 className="text-2xl font-semibold text-silver-light mb-6 text-center">
            Como deseja começar?
          </h2>
          
          <div className="space-y-4">
            {/* Create Room */}
            <button
              onClick={handleCreateRoom}
              className="w-full btn-primary text-lg py-4 group"
            >
              <div className="flex items-center justify-center space-x-3">
                <svg className="w-6 h-6 group-hover:scale-110 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
                </svg>
                <span>Criar Nova Sala</span>
              </div>
            </button>

            {/* Join Queue */}
            <button
              onClick={handleJoinQueue}
              className="w-full btn-primary text-lg py-4 group"
            >
              <div className="flex items-center justify-center space-x-3">
                <svg className="w-6 h-6 group-hover:scale-110 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                </svg>
                <span>Entrar na Fila</span>
              </div>
            </button>
          </div>
        </div>

        {/* Join Existing Room */}
        <div className="card-metallic p-8">
          <h3 className="text-xl font-semibold text-silver-light mb-4 text-center">
            Entrar em Sala Existente
          </h3>
          
          <div className="space-y-4">
            <input
              type="text"
              placeholder="Código da sala"
              value={roomId}
              onChange={(e) => setRoomId(e.target.value)}
              className="w-full input-metallic text-center text-lg tracking-wider"
              onKeyPress={(e) => e.key === 'Enter' && handleJoinRoom()}
            />
            
            <button
              onClick={handleJoinRoom}
              disabled={!roomId.trim()}
              className="w-full btn-secondary text-lg py-3 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:scale-100 disabled:hover:shadow-none group"
            >
              <div className="flex items-center justify-center space-x-3">
                <svg className="w-5 h-5 group-hover:scale-110 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 16l-4-4m0 0l4-4m-4 4h14m-5 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h7a3 3 0 013 3v1" />
                </svg>
                <span>Entrar na Sala</span>
              </div>
            </button>
          </div>
        </div>

        {/* Footer */}
        <div className="text-center mt-8">
          <p className="text-silver-dark text-sm">
            Todas as mensagens são criptografadas de ponta a ponta
          </p>
        </div>
      </div>
    </div>
  )
}

export default MainInterface

