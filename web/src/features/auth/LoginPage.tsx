import { ArrowRight, Eye, EyeOff, Lock, User as UserIcon } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Navigate } from 'react-router'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { Brand } from '../../components/Brand'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { api, toApiError, type ApiError } from '../../lib/api'
import type { User } from '../../lib/types'

export function LoginPage() {
  const { user } = useAuth()

  if (user) return <Navigate to="/" replace />

  return (
    <div className="grid min-h-dvh lg:grid-cols-2">
      <section className="login-grid hidden flex-col justify-between bg-navy-soft p-16 lg:flex">
        <Brand />
        <div>
          <p className="text-4xl font-bold text-white">Digitalisasi Pencatatan Tamu PT PLN Icon Plus</p>
          <p className="mt-4 max-w-md text-base text-nav-text">
            Ekstraksi Identitas Otomatis Berbasis CCA & OCR
          </p>
        </div>
        <span />
      </section>
      <main className="flex items-center justify-center p-4">
        <LoginForm />
      </main>
    </div>
  )
}

function LoginForm() {
  const { setUser } = useAuth()
  const [pending, setPending] = useState(false)
  const [visible, setVisible] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setPending(true)
    setError(null)
    try {
      setUser(await api<User>('POST', '/login', Object.fromEntries(form)))
    } catch (reason) {
      setError(toApiError(reason))
      setPending(false)
    }
  }

  const VisibilityIcon = visible ? EyeOff : Eye
  return (
    <form
      onSubmit={submit}
      noValidate
      className="w-full max-w-[400px] space-y-5 rounded-xl border border-line bg-surface p-6 shadow-sm lg:p-8"
    >
      <div>
        <h1 className="text-2xl/8 font-bold">Masuk ke Akun</h1>
        <p className="mt-1 text-muted">Masukkan kredensial petugas atau administrator.</p>
      </div>
      <Field
        label="Username atau Email"
        name="identifier"
        autoComplete="username"
        autoCapitalize="none"
        error={error?.fields.identifier}
        icon={<UserIcon size={20} strokeWidth={1.75} aria-hidden />}
      />
      <Field
        label="Kata Sandi"
        name="password"
        type={visible ? 'text' : 'password'}
        autoComplete="current-password"
        error={error?.fields.password}
        icon={<Lock size={20} strokeWidth={1.75} aria-hidden />}
        action={
          <button
            type="button"
            aria-label={visible ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
            onClick={() => setVisible(!visible)}
            className="-mr-2 grid size-10 place-items-center rounded-lg"
          >
            <VisibilityIcon size={20} strokeWidth={1.75} aria-hidden />
          </button>
        }
      />
      <Button type="submit" disabled={pending} className="w-full">
        {pending ? 'Memproses...' : 'Masuk ke Sistem'}
        <ArrowRight size={20} strokeWidth={1.75} aria-hidden />
      </Button>
      {error && <Alert title="Gagal masuk" message={error.message} />}
      <p className="text-center text-xs text-muted">Lupa kata sandi? Hubungi administrator.</p>
    </form>
  )
}
