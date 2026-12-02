import { Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router'
import { useAuth } from '../../app/AuthProvider'
import { Badge } from '../../components/Badge'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Cell, DataTable, PAGE_SIZE } from '../../components/DataTable'
import { PageHeader } from '../../components/PageHeader'
import { api } from '../../lib/api'
import { can, type List, type RoleOption, type User } from '../../lib/types'
import { useResource } from '../../lib/useResource'
import { UserForm } from './UserForm'

export function UsersPage() {
  const { user } = useAuth()
  const [params, setParams] = useSearchParams()
  const [editing, setEditing] = useState<User | 'new' | null>(null)
  const [deleting, setDeleting] = useState<User | null>(null)
  const page = Math.max(1, Number(params.get('page')) || 1)
  const query = params.get('q') ?? ''
  const resource = useResource(`${page}:${query}`, (signal) =>
    api<List<User>>('GET', `/users?${new URLSearchParams({ q: query, page: String(page), limit: String(PAGE_SIZE) })}`, undefined, signal),
  )
  const roles = useResource('roles', (signal) => api<RoleOption[]>('GET', '/roles/options', undefined, signal))
  const manageable = (target: User) => roles.data?.some((role) => role.id === target.role_id) ?? false

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setParams({ q: String(new FormData(event.currentTarget).get('q')) })
  }

  async function remove(target: User) {
    await api('DELETE', `/users/${target.id}`)
    setDeleting(null)
    resource.reload()
  }

  return (
    <>
      <PageHeader title="Manajemen User" description="Kelola akun petugas dan administrator.">
        {can(user, 'user:create') && (
          <Button onClick={() => setEditing('new')}>
            <Plus size={20} strokeWidth={1.75} aria-hidden />
            Tambah Pengguna
          </Button>
        )}
      </PageHeader>
      <Card>
        <form role="search" onSubmit={search} className="mb-4 flex max-w-md gap-2">
          <input
            name="q"
            defaultValue={query}
            aria-label="Cari pengguna"
            placeholder="Nama, username, atau email"
            className="h-11 min-w-0 flex-1 rounded-lg border border-line px-3 lg:h-10"
          />
          <Button type="submit" variant="secondary" aria-label="Cari">
            <Search size={20} strokeWidth={1.75} aria-hidden />
          </Button>
        </form>
        <DataTable
          label="Daftar pengguna"
          headers={['Nama', 'Username', 'Email', 'Role', 'Status', 'Aksi']}
          resource={resource}
          empty="Tidak ada pengguna yang cocok."
          page={page}
          onPage={(next) => setParams({ q: query, page: String(next) })}
          row={(item) => (
            <>
              <Cell className="font-semibold">{item.name}</Cell>
              <Cell>@{item.username}</Cell>
              <Cell>{item.email}</Cell>
              <Cell>
                <Badge tone="info">{item.role}</Badge>
              </Cell>
              <Cell>
                <Badge tone={item.active ? 'success' : 'muted'}>{item.active ? 'Aktif' : 'Nonaktif'}</Badge>
              </Cell>
              <Cell className="whitespace-nowrap">
                {can(user, 'user:update') && manageable(item) && (
                  <Button variant="ghost" aria-label={`Ubah ${item.name}`} onClick={() => setEditing(item)}>
                    <Pencil size={20} strokeWidth={1.75} aria-hidden />
                  </Button>
                )}
                {can(user, 'user:delete') && manageable(item) && item.id !== user?.id && (
                  <Button variant="ghost" aria-label={`Hapus ${item.name}`} onClick={() => setDeleting(item)}>
                    <Trash2 size={20} strokeWidth={1.75} className="text-danger" aria-hidden />
                  </Button>
                )}
              </Cell>
            </>
          )}
        />
      </Card>
      {editing && (
        <UserForm
          user={editing === 'new' ? null : editing}
          isSelf={editing !== 'new' && editing.id === user?.id}
          roles={roles.data ?? []}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            resource.reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Hapus Pengguna Ini?"
          message={`Akun ${deleting.name} (@${deleting.username}) tidak dapat masuk lagi. Riwayat audit tetap tersimpan.`}
          confirmLabel="Ya, Hapus Akun"
          onConfirm={() => remove(deleting)}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  )
}
