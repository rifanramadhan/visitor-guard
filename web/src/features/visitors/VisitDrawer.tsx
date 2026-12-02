import { X } from 'lucide-react'
import { useState } from 'react'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { CategoryBadge, StatusBadge } from '../../components/Badge'
import { Button } from '../../components/Button'
import { Modal } from '../../components/Modal'
import { api, toApiError } from '../../lib/api'
import { formatDate, formatDateTime, formatDuration } from '../../lib/format'
import { can, type Visit } from '../../lib/types'
import { useResource } from '../../lib/useResource'

type Props = { id: number; onClose: () => void; onChange: () => void }

const genders = { '': '-', male: 'Laki-laki', female: 'Perempuan' }

export function VisitDrawer({ id, onClose, onChange }: Props) {
  const { user } = useAuth()
  const { data: visit, error, reload } = useResource(String(id), (signal) =>
    api<Visit>('GET', `/visits/${id}`, undefined, signal),
  )
  const [confirming, setConfirming] = useState(false)
  const [pending, setPending] = useState(false)
  const [failure, setFailure] = useState('')

  async function checkOut() {
    setPending(true)
    setFailure('')
    try {
      await api('POST', `/visits/${id}/checkout`)
      setConfirming(false)
      reload()
      onChange()
    } catch (reason) {
      setFailure(toApiError(reason).message)
    } finally {
      setPending(false)
    }
  }

  return (
    <Modal
      label="Detail pengunjung"
      onClose={onClose}
      className="mr-0 ml-auto h-dvh max-h-none w-[480px] bg-surface open:flex open:flex-col"
    >
      <header className="flex items-center justify-between border-b border-line p-4">
        <h2 className="text-base/6 font-semibold">Detail Pengunjung</h2>
        <button
          type="button"
          aria-label="Tutup detail"
          onClick={onClose}
          className="grid size-11 place-items-center rounded-lg hover:bg-canvas"
        >
          <X size={20} strokeWidth={1.75} aria-hidden />
        </button>
      </header>
      <div className="flex-1 space-y-4 overflow-y-auto p-4">
        {error && <Alert title="Detail gagal dimuat" message={error} />}
        {!visit && !error && <p role="status">Memuat...</p>}
        {visit && <VisitDetail visit={visit} />}
      </div>
      {visit?.status === 'checked_in' && can(user, 'visitor:update') && (
        <footer className="space-y-3 border-t border-line p-4">
          {failure && <Alert title="Check-out gagal" message={failure} />}
          {confirming ? (
            <>
              <p className="text-center">Check-out {visit.name} sekarang?</p>
              <div className="grid grid-cols-2 gap-3">
                <Button variant="secondary" disabled={pending} onClick={() => setConfirming(false)}>
                  Batal
                </Button>
                <Button variant="danger" disabled={pending} onClick={checkOut}>
                  Ya, Check-out
                </Button>
              </div>
            </>
          ) : (
            <Button variant="danger" className="w-full" onClick={() => setConfirming(true)}>
              Proses Check-out
            </Button>
          )}
        </footer>
      )}
    </Modal>
  )
}

function VisitDetail({ visit }: { visit: Visit }) {
  const birth = [visit.birth_place, visit.birth_date && formatDate(visit.birth_date)].filter(Boolean).join(', ')
  const rows = [
    ['Nama Lengkap', visit.name],
    [visit.document_type === 'ktp' ? 'NIK' : 'Nomor SIM', visit.identity_number],
    ['Tempat / Tanggal Lahir', birth],
    ['Jenis Kelamin', genders[visit.gender]],
    ['Alamat', visit.address],
    ['Perusahaan', visit.company],
    ['PIC yang Dituju', visit.host],
    ['Nomor Work Permit (PTW)', visit.work_permit_number],
    ['Keperluan', visit.purpose],
    ['Check-in', formatDateTime(visit.checked_in_at)],
    ['Check-out', formatDateTime(visit.checked_out_at)],
    ['Durasi', formatDuration(visit.checked_in_at, visit.checked_out_at)],
    ['Petugas Verifikator', visit.verifier],
  ]
  return (
    <>
      <div className="flex flex-wrap gap-2">
        <StatusBadge status={visit.status} />
        <CategoryBadge category={visit.category} />
      </div>
      <img
        src={`/api/visits/${visit.id}/photo`}
        alt={`Foto identitas ${visit.name}`}
        className="w-full rounded-xl border border-line"
      />
      <dl className="rounded-xl bg-info-soft p-4">
        {rows.map(([label, value]) => (
          <div key={label} className="flex justify-between gap-6 py-2">
            <dt className="shrink-0 text-muted">{label}</dt>
            <dd className="min-w-0 text-right font-semibold break-words">{value || '-'}</dd>
          </div>
        ))}
      </dl>
    </>
  )
}
