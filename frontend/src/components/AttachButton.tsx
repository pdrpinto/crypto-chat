import { useRef } from 'react'

interface AttachButtonProps {
  onPick: (file: File) => void
}

export default function AttachButton({ onPick }: AttachButtonProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  return (
    <div>
      <button
        type="button"
        className="btn-secondary p-2 rounded-lg"
        onClick={() => inputRef.current?.click()}
        title="Anexar arquivo"
      >
        <svg xmlns="http://www.w3.org/2000/svg" className="h-5 w-5 text-silver" viewBox="0 0 20 20" fill="currentColor">
          <path d="M8 4a4 4 0 00-4 4v6a4 4 0 108 0V8a2 2 0 10-4 0v6a1 1 0 102 0V8h2v6a3 3 0 11-6 0V8a3 3 0 116 0v6a5 5 0 11-10 0V8a6 6 0 1112 0v7h-2V8a4 4 0 10-8 0v6a2 2 0 104 0V8H8v6a1 1 0 11-2 0V8a3 3 0 116 0v6a4 4 0 11-8 0V8a5 5 0 1110 0v7a1 1 0 11-2 0V8a3 3 0 10-6 0v6a2 2 0 104 0V8a1 1 0 10-2 0v6a3 3 0 11-6 0V8a6 6 0 1112 0v7a2 2 0 11-4 0V8a4 4 0 10-8 0v6a5 5 0 1010 0V8a6 6 0 10-12 0v7h2V8a4 4 0 118 0v6a3 3 0 11-6 0V8a2 2 0 114 0v6a1 1 0 11-2 0V8a3 3 0 116 0v6a2 2 0 11-4 0V8a1 1 0 112 0v6a4 4 0 11-8 0V8a5 5 0 1110 0v7a3 3 0 11-6 0V8a2 2 0 014 0v7h-2V8a1 1 0 10-2 0v7h-2V8z" />
        </svg>
      </button>
      <input
        ref={inputRef}
        type="file"
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0]
          if (f) onPick(f)
          e.currentTarget.value = ''
        }}
      />
    </div>
  )
}



