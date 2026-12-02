import type { ReactNode } from 'react'
import { categoryLabels, statusLabels } from '../lib/labels'
import type { Category, Status } from '../lib/types'

const tones = {
  info: 'bg-info-soft text-primary',
  success: 'bg-success-soft text-success',
  warning: 'bg-warning-soft text-warning',
  muted: 'bg-canvas text-muted',
}

export function Badge({ tone, children }: { tone: keyof typeof tones; children: ReactNode }) {
  return (
    <span className={`inline-block rounded-full px-2.5 py-1 text-xs font-semibold whitespace-nowrap ${tones[tone]}`}>
      {children}
    </span>
  )
}

export function CategoryBadge({ category }: { category: Category }) {
  return <Badge tone={category === 'data_center' ? 'warning' : 'info'}>{categoryLabels[category]}</Badge>
}

export function StatusBadge({ status }: { status: Status }) {
  return <Badge tone={status === 'checked_in' ? 'success' : 'muted'}>{statusLabels[status]}</Badge>
}
