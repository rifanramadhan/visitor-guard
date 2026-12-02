import type { ReactNode } from 'react'

type Props = { title: string; description: string; children?: ReactNode }

export function PageHeader({ title, description, children }: Props) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 className="text-2xl/8 font-bold">{title}</h1>
        <p className="mt-1 text-muted">{description}</p>
      </div>
      {children}
    </div>
  )
}
