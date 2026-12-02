import { useState, type FormEvent } from 'react'
import { Alert } from '../../components/Alert'
import { Button } from '../../components/Button'
import { Field, SelectField } from '../../components/Field'
import { Modal } from '../../components/Modal'
import { api, toApiError, type ApiError } from '../../lib/api'
import type { RoleOption, User } from '../../lib/types'

type Props = { user: User | null; isSelf: boolean; roles: RoleOption[]; onClose: () => void; onSaved: () => void }

export function UserForm({ user, isSelf, roles, onClose, onSaved }: Props) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)
  const fields = error?.fields ?? {}
  const title = user ? 'Ubah Pengguna' : 'Tambah Pengguna Baru'

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const body = {
      name: form.get('name'),
      username: form.get('username'),
      email: form.get('email'),
      password: form.get('password'),
      role_id: isSelf ? user?.role_id : Number(form.get('role_id')),
      active: isSelf || form.get('active') === 'on',
    }
    setPending(true)
    setError(null)
    try {
      await (user ? api('PUT', `/users/${user.id}`, body) : api('POST', '/users', body))
      onSaved()
    } catch (reason) {
      setError(toApiError(reason))
      setPending(false)
    }
  }

  return (
    <Modal label={title} onClose={onClose} className="m-auto w-[640px] rounded-2xl bg-surface p-6">
      <form onSubmit={submit} noValidate className="space-y-4">
        <h2 className="text-lg font-semibold">{title}</h2>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Nama Lengkap" name="name" defaultValue={user?.name} error={fields.name} />
          <Field label="Username" name="username" autoCapitalize="none" defaultValue={user?.username} error={fields.username} />
          <Field label="Email" name="email" type="email" defaultValue={user?.email} error={fields.email} />
          <Field
            label={user ? 'Kata Sandi Baru (opsional)' : 'Kata Sandi (minimal 12 karakter)'}
            name="password"
            type="password"
            autoComplete="new-password"
            error={fields.password}
          />
          {!isSelf && (
            <SelectField label="Role" name="role_id" defaultValue={user?.role_id ?? ''} error={fields.role_id}>
              <option value="">Pilih role</option>
              {roles.map((role) => (
                <option key={role.id} value={role.id}>
                  {role.name}
                </option>
              ))}
            </SelectField>
          )}
        </div>
        {!isSelf && (
          <label className="flex items-center gap-2">
            <input type="checkbox" name="active" defaultChecked={user?.active ?? true} className="size-5" />
            Akun aktif
          </label>
        )}
        {error && <Alert title="Gagal disimpan" message={error.message} />}
        <div className="flex justify-end gap-3">
          <Button variant="secondary" onClick={onClose} disabled={pending}>
            Batal
          </Button>
          <Button type="submit" disabled={pending}>
            Simpan Pengguna
          </Button>
        </div>
      </form>
    </Modal>
  )
}
