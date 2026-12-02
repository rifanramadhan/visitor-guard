export type User = {
  id: number
  username: string
  email: string
  name: string
  role_id: number
  role: string
  active: boolean
  created_at: string
  permissions?: string[]
}

export type List<T> = { items: T[]; total: number }

export type RoleOption = { id: number; name: string }

export type Role = RoleOption & { description: string; user_count: number; permissions: string[] }

export type Category = 'regular' | 'vendor' | 'data_center'

export type Status = 'checked_in' | 'checked_out'

export type VisitSummary = {
  id: number
  document_type: 'ktp' | 'sim'
  identity_number: string
  name: string
  category: Category
  company: string
  host: string
  purpose: string
  status: Status
  checked_in_at: string
  checked_out_at: string | null
}

export type Visit = VisitSummary & {
  birth_place: string
  birth_date: string
  gender: '' | 'male' | 'female'
  address: string
  work_permit_number: string
  verifier: string
}

export type Dashboard = {
  today: number
  active: number
  checked_out: number
  regular: number
  vendor: number
  data_center: number
  trend: { label: string; check_in: number; check_out: number }[]
}

export type AuditLog = {
  id: number
  actor: string
  action: string
  entity: string
  entity_id: number | null
  ip: string
  created_at: string
}

export function can(user: User | null, permission: string) {
  return user?.permissions?.includes(permission) ?? false
}
