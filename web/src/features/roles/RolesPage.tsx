import { Plus } from 'lucide-react'
import { useState } from 'react'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { Button } from '../../components/Button'
import { PageHeader } from '../../components/PageHeader'
import { api } from '../../lib/api'
import { can, type List, type Role } from '../../lib/types'
import { useResource } from '../../lib/useResource'
import { RoleForm } from './RoleForm'

const blank: Role = { id: 0, name: '', description: '', user_count: 0, permissions: [] }

export function RolesPage() {
  const { user } = useAuth()
  const { data, error, reload } = useResource('roles', (signal) => api<List<Role>>('GET', '/roles', undefined, signal))
  const [selectedId, setSelectedId] = useState(1)
  const [saved, setSaved] = useState(0)

  if (error)
    return (
      <div className="space-y-4">
        <Alert title="Role gagal dimuat" message={error} />
        <Button onClick={reload}>Coba Lagi</Button>
      </div>
    )
  if (!data)
    return (
      <p role="status" className="text-muted">
        Memuat...
      </p>
    )

  const selected = selectedId === 0 ? blank : (data.items.find((role) => role.id === selectedId) ?? data.items[0])

  function select(id: number) {
    setSaved(0)
    setSelectedId(id)
  }

  function finish(id: number) {
    setSelectedId(id)
    setSaved(saved + 1)
    reload()
  }

  return (
    <>
      <PageHeader title="Manajemen Role" description="Atur izin untuk setiap kelompok pengguna.">
        {can(user, 'role:create') && (
          <Button onClick={() => select(0)}>
            <Plus size={20} strokeWidth={1.75} aria-hidden />
            Role Baru
          </Button>
        )}
      </PageHeader>
      {saved > 0 && (
        <div className="mb-6">
          <Alert tone="success" title="Berhasil" message="Perubahan role sudah disimpan." />
        </div>
      )}
      <div className="grid items-start gap-6 lg:grid-cols-[300px_1fr]">
        <div className="space-y-3">
          {data.items.map((role) => (
            <button
              key={role.id}
              type="button"
              aria-pressed={role.id === selected.id}
              onClick={() => select(role.id)}
              className={`block w-full rounded-xl border p-4 text-left ${role.id === selected.id ? 'border-primary bg-info-soft' : 'border-line bg-surface'}`}
            >
              <span className="block font-semibold">{role.name}</span>
              <span className="block text-xs text-muted">{role.description}</span>
              <span className="mt-2 block text-xs font-semibold text-primary">{role.user_count} pengguna</span>
            </button>
          ))}
        </div>
        <RoleForm key={`${selected.id}:${JSON.stringify(selected)}`} role={selected} onSaved={finish} />
      </div>
    </>
  )
}
