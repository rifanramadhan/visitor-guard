import { Shield } from 'lucide-react'

export function Brand() {
  return (
    <div className="flex items-center gap-3">
      <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-accent text-white">
        <Shield size={20} strokeWidth={1.75} aria-hidden />
      </span>
      <div>
        <p className="text-base font-bold text-white">Visitor Guard</p>
        <p className="text-xs text-nav-text">Buku Tamu Data Center</p>
      </div>
    </div>
  )
}
