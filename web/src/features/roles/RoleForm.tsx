import { useState, type FormEvent } from 'react'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Field } from '../../components/Field'
import { api, toApiError, type ApiError } from '../../lib/api'
import { actionLabels, moduleLabels, modulePermissions } from '../../lib/labels'
import { can, type Role } from '../../lib/types'

const superAdminId = 1

export function RoleForm({ role, onSaved }: { role: Role; onSaved: (id: number) => void }) {
  const { user } = useAuth()
  const [name, setName] = useState(role.name)
  const [description, setDescription] = useState(role.description)
  const [permissions, setPermissions] = useState(role.permissions)
  const [pending, setPending] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)

  const isNew = role.id === 0
  const locked =
    role.id === superAdminId || role.id === user?.role_id || role.permissions.some((permission) => !can(user, permission))
  const editable = !locked && can(user, isNew ? 'role:create' : 'role:update')

  function toggle(permission: string) {
    setPermissions((current) =>
      current.includes(permission) ? current.filter((item) => item !== permission) : [...current, permission],
    )
  }

  function reset() {
    setName(role.name)
    setDescription(role.description)
    setPermissions(role.permissions)
    setError(null)
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const body = { name, description, permissions }
    setPending(true)
    setError(null)
    try {
      if (isNew) {
        onSaved((await api<{ id: number }>('POST', '/roles', body)).id)
      } else {
        await api('PUT', `/roles/${role.id}`, body)
        onSaved(role.id)
      }
    } catch (reason) {
      setError(toApiError(reason))
    } finally {
      setPending(false)
    }
  }

  async function remove() {
    await api('DELETE', `/roles/${role.id}`)
    setDeleting(false)
    onSaved(superAdminId)
  }

  return (
    <Card title={isNew ? 'Role Baru' : `Matriks Perizinan: ${role.name}`}>
      <form onSubmit={submit} noValidate className="space-y-4">
        {locked && <p className="rounded-lg bg-warning-soft p-3 text-xs text-warning">Role ini tidak dapat Anda ubah.</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Nama Role" value={name} disabled={!editable} onChange={(e) => setName(e.target.value)} error={error?.fields.name} />
          <Field
            label="Deskripsi"
            value={description}
            disabled={!editable}
            onChange={(e) => setDescription(e.target.value)}
            error={error?.fields.description}
          />
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left">
            <thead>
              <tr className="bg-canvas text-xs text-muted">
                <th scope="col" className="p-3 font-semibold">
                  Modul
                </th>
                {Object.values(actionLabels).map((label) => (
                  <th key={label} scope="col" className="p-3 text-center font-semibold">
                    {label}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {Object.entries(modulePermissions).map(([module, actions]) => (
                <tr key={module} className="border-t border-line">
                  <th scope="row" className="p-3 font-semibold whitespace-nowrap">
                    {moduleLabels[module]}
                  </th>
                  {Object.keys(actionLabels).map((action) => (
                    <td key={action} className="p-3 text-center">
                      {actions.includes(action) ? (
                        <input
                          type="checkbox"
                          aria-label={`${moduleLabels[module]}: ${actionLabels[action]}`}
                          checked={permissions.includes(`${module}:${action}`)}
                          disabled={!editable || !can(user, `${module}:${action}`)}
                          onChange={() => toggle(`${module}:${action}`)}
                          className="size-5"
                        />
                      ) : (
                        <span className="text-muted">-</span>
                      )}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {error && <Alert title="Gagal disimpan" message={error.message} />}
        <div className="flex flex-wrap justify-end gap-3">
          {!isNew && !locked && can(user, 'role:delete') && (
            <Button variant="danger" className="mr-auto" onClick={() => setDeleting(true)}>
              Hapus Role
            </Button>
          )}
          {editable && (
            <>
              <Button variant="secondary" onClick={reset} disabled={pending}>
                Reset
              </Button>
              <Button type="submit" disabled={pending}>
                Simpan Perubahan
              </Button>
            </>
          )}
        </div>
      </form>
      {deleting && (
        <ConfirmDialog
          title="Hapus Role Ini?"
          message={`Role ${role.name} akan dihapus permanen.`}
          confirmLabel="Ya, Hapus Role"
          onConfirm={remove}
          onClose={() => setDeleting(false)}
        />
      )}
    </Card>
  )
}
