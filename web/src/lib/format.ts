const options = (extra: Intl.DateTimeFormatOptions) =>
  new Intl.DateTimeFormat('id-ID', { timeZone: 'Asia/Jakarta', ...extra })

const longDay = options({ weekday: 'long', day: 'numeric', month: 'short', year: 'numeric' })
const day = options({ day: 'numeric', month: 'short', year: 'numeric' })
const shortDay = options({ day: 'numeric', month: 'short' })
const time = options({ hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

const formatTime = (date: Date) => `${time.format(date).replace('.', ':')} WIB`

export const formatClock = (date: Date) => `${longDay.format(date)} • ${formatTime(date)}`

export function formatDateTime(value: string | null) {
  if (!value) return '-'
  const date = new Date(value)
  return `${day.format(date)}, ${formatTime(date)}`
}

export const formatDate = (value: string) => (value ? day.format(new Date(value)) : '-')

export const formatBucket = (label: string) =>
  label.length === 2 ? `${label}:00` : shortDay.format(new Date(label))

export function formatDuration(from: string, to: string | null) {
  const minutes = Math.max(0, Math.floor(((to ? Date.parse(to) : Date.now()) - Date.parse(from)) / 60_000))
  return minutes < 60 ? `${minutes} menit` : `${Math.floor(minutes / 60)} jam ${minutes % 60} menit`
}

export const initials = (name: string) =>
  name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0].toUpperCase())
    .join('')
