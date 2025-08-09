import { useState, useEffect } from 'react'

interface UsernameModalProps {
  onSubmit: (username: string) => void
  onClose: () => void
}

const UsernameModal = ({ onSubmit, onClose }: UsernameModalProps) => {
  const [username, setUsername] = useState('')
  const [isValid, setIsValid] = useState(false)

  useEffect(() => {
    setIsValid(username.trim().length >= 2 && username.trim().length <= 20)
  }, [username])

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (isValid) {
      onSubmit(username.trim())
    }
  }

  const handleBackdropClick = (e: React.MouseEvent) => {
    if (e.target === e.currentTarget) {
      onClose()
    }
  }

  return (
    <div 
      className="fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50"
      onClick={handleBackdropClick}
    >
      <div className="card-metallic p-8 w-full max-w-md mx-auto animate-in fade-in duration-300">
        <div className="text-center mb-6">
          <h2 className="text-2xl font-semibold text-silver-light mb-2">
            Escolha seu nome
          </h2>
          <p className="text-silver text-sm">
            Este será seu nome temporário na sessão
          </p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-6">
          <div>
            <input
              type="text"
              placeholder="Digite seu nome..."
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="w-full input-metallic text-center text-lg"
              autoFocus
              maxLength={20}
            />
            <div className="mt-2 text-center">
              <span className={`text-sm ${
                username.length === 0 ? 'text-silver-dark' :
                isValid ? 'text-accent-green' : 'text-red-400'
              }`}>
                {username.length}/20 caracteres
                {username.length > 0 && !isValid && (
                  <span className="block">Nome deve ter entre 2 e 20 caracteres</span>
                )}
              </span>
            </div>
          </div>

          <div className="flex space-x-3">
            <button
              type="button"
              onClick={onClose}
              className="flex-1 btn-secondary"
            >
              Cancelar
            </button>
            <button
              type="submit"
              disabled={!isValid}
              className="flex-1 btn-primary disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:scale-100 disabled:hover:shadow-none"
            >
              Continuar
            </button>
          </div>
        </form>

        <div className="mt-6 text-center">
          <p className="text-silver-dark text-xs">
            Seu nome será usado apenas durante esta sessão
          </p>
        </div>
      </div>
    </div>
  )
}

export default UsernameModal

