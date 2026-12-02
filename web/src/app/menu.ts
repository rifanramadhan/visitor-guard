import { ClipboardList, LayoutDashboard, ScanLine, ShieldCheck, UserCog, Users } from 'lucide-react'

export const menu = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard, permission: 'dashboard:view' },
  { to: '/tamu', label: 'Daftar Tamu', icon: Users, permission: 'visitor:view' },
  { to: '/scan', label: 'Scan KTP/SIM', icon: ScanLine, permission: 'scan:create' },
  { to: '/pengguna', label: 'Manajemen User', icon: UserCog, permission: 'user:view' },
  { to: '/role', label: 'Manajemen Role', icon: ShieldCheck, permission: 'role:view' },
  { to: '/audit', label: 'Audit Log', icon: ClipboardList, permission: 'audit:view' },
]
