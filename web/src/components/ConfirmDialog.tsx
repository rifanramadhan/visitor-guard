import { useState } from 'react'
import { toApiError } from '../lib/api'
import { Alert } from './Alert'
import { Button } from './Button'
import { Modal } from './Modal'

type Props = {
  title: string
  message: string
  confirmLabel: string
  onConfirm: () => Promise<void>
  onClose: () => void
}

export function ConfirmDialog({ title, message, confirmLabel, onConfirm, onClose }: Props) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')

  async function confirm() {
    setPending(true)
    setError('')
    try {
      await onConfirm()
    } catch (reason) {
      setError(toApiError(reason).message)
      setPending(false)
    }
  }

  return (
    <Modal label={title} onClose={onClose}>
      <h2 className="text-center text-lg font-semibold">{title}</h2>
      <p className="mt-2 mb-6 text-center text-muted">{message}</p>
      {error && <Alert title="Gagal diproses" message={error} />}
      <div className="mt-4 grid grid-cols-2 gap-3">
        <Button variant="secondary" onClick={onClose} disabled={pending}>
          Batal
        </Button>
        <Button variant="danger" onClick={confirm} disabled={pending}>
          {confirmLabel}
        </Button>
      </div>
    </Modal>
  )
}
