import { useEffect, useRef, useState, type ReactNode } from 'react'

type Props = { label: string; onClose: () => void; className?: string; children: ReactNode }

export function Modal({ label, onClose, className = 'm-auto w-[440px] rounded-2xl bg-surface p-6', children }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const [trigger] = useState(() => document.activeElement)

  useEffect(() => {
    if (!ref.current?.open) ref.current?.showModal()
    return () => {
      if (trigger instanceof HTMLElement) trigger.focus()
    }
  }, [trigger])

  return (
    <dialog
      ref={ref}
      aria-label={label}
      onClose={onClose}
      className={`max-w-[calc(100vw-32px)] text-ink shadow-xl ${className}`}
    >
      {children}
    </dialog>
  )
}
