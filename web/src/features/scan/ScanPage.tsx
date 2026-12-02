import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Field, SelectField, TextAreaField } from '../../components/Field'
import { PageHeader } from '../../components/PageHeader'
import { api, toApiError, type ApiError } from '../../lib/api'
import { categoryLabels } from '../../lib/labels'
import type { DocumentType, Identity } from './parseIdentity'
import { PhotoCapture } from './PhotoCapture'
import { readIdentity } from './readIdentity'

const documents: Record<DocumentType, string> = { ktp: 'e-KTP', sim: 'SIM' }

const ocrMessages = {
  idle: '',
  reading: 'Membaca dokumen, bisa beberapa detik...',
  done: 'Data terisi dari OCR. Cocokkan setiap isian dengan dokumen fisik.',
  empty: 'OCR tidak menemukan data. Luruskan kartu, ambil foto lebih dekat dan terang, atau isi manual.',
  failed: 'OCR tidak dapat dijalankan. Isi data secara manual.',
}

type SavedVisit = { id: number; work_permit_number: string }

export function ScanPage() {
  const [saved, setSaved] = useState({ count: 0, name: '', permit: '' })
  return (
    <>
      <PageHeader title="Registrasi Tamu" description="Foto KTP/SIM, isi data, lalu cocokkan dengan dokumen fisik." />
      {saved.name && (
        <div className="mb-6">
          <Alert tone="success" title="Check-in berhasil" message={`${saved.name} sudah tercatat masuk.${saved.permit && ` Nomor PTW: ${saved.permit}`}`} />
        </div>
      )}
      <CheckInForm key={saved.count} onSaved={(name, permit) => setSaved({ count: saved.count + 1, name, permit })} />
    </>
  )
}

function CheckInForm({ onSaved }: { onSaved: (name: string, permit: string) => void }) {
  const { user } = useAuth()
  const [documentType, setDocumentType] = useState<DocumentType>('ktp')
  const [requested, setRequested] = useState<DocumentType | null>(null)
  const [category, setCategory] = useState('regular')
  const [photo, setPhoto] = useState<Blob | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)
  const [ocr, setOcr] = useState<keyof typeof ocrMessages>('idle')
  const formRef = useRef<HTMLFormElement>(null)
  const filled = useRef<Identity>({})
  const fields = error?.fields ?? {}

  useEffect(() => {
    const controls = formRef.current?.elements
    const verified = controls?.namedItem('verified') as HTMLInputElement
    verified.checked = false
    for (const [name, value] of Object.entries(filled.current)) {
      const control = controls?.namedItem(name) as HTMLInputElement
      if (control.value === value) control.value = ''
    }
    filled.current = {}
    setOcr(photo ? 'reading' : 'idle')
    if (!photo) return

    const controller = new AbortController()
    readIdentity(photo, requested, documentType, controller.signal)
      .then(({ type, identity }) => {
        if (controller.signal.aborted) return
        setDocumentType(type)
        for (const [name, value] of Object.entries(identity)) {
          const control = controls?.namedItem(name) as HTMLInputElement
          if (!control.value) control.value = value
        }
        filled.current = identity
        verified.checked = false
        setOcr(Object.keys(identity).length > 0 ? 'done' : 'empty')
      })
      .catch(() => {
        if (!controller.signal.aborted) setOcr('failed')
      })
    return () => controller.abort()
  }, [photo, requested])

  function changePhoto(next: Blob | null) {
    setRequested(null)
    setPhoto(next)
  }

  function changeType(type: DocumentType) {
    setDocumentType(type)
    setRequested(type)
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    if (photo) form.set('photo', photo, 'identity')
    setPending(true)
    setError(null)
    try {
      const visit = await api<SavedVisit>('POST', '/visits', form)
      onSaved(String(form.get('name')), visit.work_permit_number)
      window.scrollTo({ top: 0 })
    } catch (reason) {
      setError(toApiError(reason))
      setPending(false)
    }
  }

  return (
    <form ref={formRef} onSubmit={submit} noValidate autoComplete="off" className="grid items-start gap-6 lg:grid-cols-2">
      <Card title="Foto Identitas">
        <fieldset className="mb-4">
          <legend className="mb-2 text-[13px]/[18px] font-semibold">Jenis Dokumen</legend>
          <div className="grid grid-cols-2 gap-3">
            {Object.entries(documents).map(([key, label]) => (
              <label
                key={key}
                className={`flex h-12 items-center gap-3 rounded-lg border px-4 font-semibold ${documentType === key ? 'border-primary bg-info-soft' : 'border-line'}`}
              >
                <input
                  type="radio"
                  name="document_type"
                  value={key}
                  checked={documentType === key}
                  onChange={() => changeType(key as DocumentType)}
                />
                {label}
              </label>
            ))}
          </div>
        </fieldset>
        <PhotoCapture photo={photo} onChange={changePhoto} error={fields.photo} />
        {ocr !== 'idle' && (
          <p role="status" className="mt-4 rounded-lg bg-warning-soft p-3 text-xs text-warning">
            {ocrMessages[ocr]}
          </p>
        )}
      </Card>
      <Card title="Data Tamu">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field
            label={documentType === 'ktp' ? 'NIK' : 'Nomor SIM'}
            name="identity_number"
            inputMode="numeric"
            maxLength={16}
            error={fields.identity_number}
          />
          <Field label="Nama Lengkap" name="name" error={fields.name} />
          <Field label="Tempat Lahir (opsional)" name="birth_place" error={fields.birth_place} />
          <Field label="Tanggal Lahir (opsional)" name="birth_date" type="date" error={fields.birth_date} />
          <SelectField label="Jenis Kelamin (opsional)" name="gender" error={fields.gender}>
            <option value="">-</option>
            <option value="male">Laki-laki</option>
            <option value="female">Perempuan</option>
          </SelectField>
          <Field label="Perusahaan (opsional)" name="company" error={fields.company} />
          <div className="sm:col-span-2">
            <TextAreaField label="Alamat (opsional)" name="address" rows={2} error={fields.address} />
          </div>
          <SelectField
            label="Kategori Tamu"
            name="category"
            value={category}
            onChange={(event) => setCategory(event.target.value)}
            error={fields.category}
          >
            {Object.entries(categoryLabels).map(([key, label]) => (
              <option key={key} value={key}>
                {label}
              </option>
            ))}
          </SelectField>
          {category === 'data_center' && (
            <p className="self-end rounded-lg bg-info-soft p-3 text-xs">Nomor PTW terbit otomatis setelah data dinyatakan sesuai dan disimpan.</p>
          )}
          <div className="sm:col-span-2">
            <Field label="PIC yang Dituju" name="host" error={fields.host} />
          </div>
          <div className="sm:col-span-2">
            <TextAreaField label="Keperluan / Deskripsi Pekerjaan" name="purpose" error={fields.purpose} />
          </div>
        </div>
        <div className="mt-4 rounded-lg bg-info-soft p-4">
          <p className="font-semibold">Petugas Verifikator: {user?.name}</p>
          <label className="mt-2 flex items-center gap-2">
            <input type="checkbox" name="verified" value="true" className="size-5" aria-invalid={Boolean(fields.verified)} />
            Data Fisik Sesuai
          </label>
          {fields.verified && (
            <p role="alert" className="mt-1 text-xs text-danger">
              {fields.verified}
            </p>
          )}
        </div>
        <div className="mt-4 space-y-4">
          {error && <Alert title="Check-in gagal" message={error.message} />}
          <Button type="submit" disabled={pending} className="w-full">
            {pending ? 'Menyimpan...' : 'Simpan & Check-in Tamu'}
          </Button>
        </div>
      </Card>
    </form>
  )
}
