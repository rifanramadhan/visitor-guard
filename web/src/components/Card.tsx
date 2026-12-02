import type { ReactNode } from 'react'

type Props = { title?: string; description?: string; action?: ReactNode; className?: string; children: ReactNode }

export function Card({ title, description, action, className = '', children }: Props) {
  return (
    <section className={`min-w-0 rounded-xl border border-line bg-surface p-4 shadow-sm lg:p-6 ${className}`}>
      {title && (
        <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 className="text-base/6 font-semibold">{title}</h2>
            {description && <p className="text-xs text-muted">{description}</p>}
          </div>
          {action}
        </div>
      )}
      {children}
    </section>
  )
}
