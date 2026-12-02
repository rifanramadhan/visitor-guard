import type { Category, Status } from './types'

export const categoryLabels: Record<Category, string> = {
  regular: 'Reguler',
  vendor: 'Magang / Vendor',
  data_center: 'Ruang Data Center',
}

export const statusLabels: Record<Status, string> = {
  checked_in: 'Sedang Check-in',
  checked_out: 'Sudah Check-out',
}

export const moduleLabels: Record<string, string> = {
  dashboard: 'Dashboard',
  visitor: 'Daftar Tamu',
  scan: 'Scan KTP/SIM',
  user: 'Manajemen User',
  role: 'Manajemen Role',
  audit: 'Audit Log',
}

export const actionLabels: Record<string, string> = {
  view: 'Lihat',
  create: 'Tambah',
  update: 'Ubah',
  delete: 'Hapus',
  export: 'Export',
}

export const modulePermissions: Record<string, string[]> = {
  dashboard: ['view'],
  visitor: ['view', 'update', 'export'],
  scan: ['create'],
  user: ['view', 'create', 'update', 'delete'],
  role: ['view', 'create', 'update', 'delete'],
  audit: ['view'],
}

export const auditActionLabels: Record<string, string> = {
  login: 'Masuk',
  login_failed: 'Gagal masuk',
  logout: 'Keluar',
  create: 'Tambah',
  update: 'Ubah',
  delete: 'Hapus',
  check_in: 'Check-in',
  check_out: 'Check-out',
  view: 'Lihat detail',
  view_photo: 'Lihat foto',
  export: 'Export',
}

export const auditEntityLabels: Record<string, string> = {
  user: 'Pengguna',
  role: 'Role',
  visit: 'Kunjungan',
}
