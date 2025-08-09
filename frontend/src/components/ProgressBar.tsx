interface ProgressBarProps {
  value: number // 0..100
}

export default function ProgressBar({ value }: ProgressBarProps) {
  const v = Math.max(0, Math.min(100, value))
  return (
    <div className="w-full h-2 bg-charcoal border border-silver-dark rounded">
      <div
        className="h-full bg-silver rounded"
        style={{ width: `${v}%`, transition: 'width 200ms ease' }}
      />
    </div>
  )
}



