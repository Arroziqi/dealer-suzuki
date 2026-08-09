export type BadgeTone = 'success' | 'warning' | 'danger' | 'neutral' | 'info'

const toneClass: Record<BadgeTone, string> = {
  success: 'bg-green-100 text-green-800',
  warning: 'bg-yellow-100 text-yellow-800',
  danger: 'bg-red-100 text-red-800',
  neutral: 'bg-gray-100 text-gray-700',
  info: 'bg-blue-100 text-blue-800',
}

export interface BadgeProps {
  tone?: BadgeTone
  label: string
}

export default function Badge({ tone = 'neutral', label }: BadgeProps) {
  return (
    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${toneClass[tone]}`}>
      {label}
    </span>
  )
}
