import { CircleAlert, CircleCheck } from 'lucide-react'

type Props = { title: string; message: string; tone?: 'danger' | 'success' }

export function Alert({ title, message, tone = 'danger' }: Props) {
  const success = tone === 'success'
  const Icon = success ? CircleCheck : CircleAlert
  return (
    <div
      role={success ? 'status' : 'alert'}
      className={`flex gap-3 rounded-lg border p-4 ${success ? 'border-success/20 bg-success-soft text-success' : 'border-danger/20 bg-danger-soft text-danger'}`}
    >
      <Icon size={20} strokeWidth={1.75} className="shrink-0" aria-hidden />
      <div>
        <p className="font-semibold">{title}</p>
        <p className="mt-0.5 text-xs">{message}</p>
      </div>
    </div>
  )
}
