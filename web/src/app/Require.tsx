import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { Alert } from '../components/Alert'
import { can } from '../lib/types'
import { useAuth } from './AuthProvider'
import { menu } from './menu'

export function Require({ permission, children }: { permission: string; children: ReactNode }) {
  const { user } = useAuth()
  const { pathname } = useLocation()

  if (can(user, permission)) return children
  const home = menu.find((item) => can(user, item.permission))
  if (pathname === '/' && home) return <Navigate to={home.to} replace />
  return <Alert title="Akses ditolak" message="Role Anda tidak memiliki izin untuk halaman ini. Hubungi administrator." />
}
