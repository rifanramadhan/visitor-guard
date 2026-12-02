import { Clock, LogOut, ServerCog, Users } from 'lucide-react'
import { useState } from 'react'
import { Area, AreaChart, CartesianGrid, Cell as Slice, Pie, PieChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { CategoryBadge } from '../../components/Badge'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Cell, DataTable } from '../../components/DataTable'
import { PageHeader } from '../../components/PageHeader'
import { api } from '../../lib/api'
import { formatBucket, formatDateTime, formatDuration } from '../../lib/format'
import { categoryLabels } from '../../lib/labels'
import { can, type Category, type Dashboard, type List, type VisitSummary } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const periods = { day: 'Hari Ini', week: '7 Hari', month: '30 Hari' }

const categoryColors: Record<Category, string> = {
  regular: 'var(--color-accent)',
  vendor: 'var(--color-chart-vendor)',
  data_center: 'var(--color-warning-line)',
}

export function DashboardPage() {
  const { user } = useAuth()
  const [period, setPeriod] = useState<keyof typeof periods>('day')
  const { data, error, reload } = useResource(period, (signal) =>
    api<Dashboard>('GET', `/dashboard?period=${period}`, undefined, signal),
  )

  if (error)
    return (
      <div className="space-y-4">
        <Alert title="Dashboard gagal dimuat" message={error} />
        <Button onClick={reload}>Coba Lagi</Button>
      </div>
    )
  if (!data)
    return (
      <p role="status" className="text-muted">
        Memuat...
      </p>
    )
  return (
    <>
      <PageHeader title="Dashboard" description="Ringkasan kunjungan hari ini." />
      <div className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4">
        <Kpi label="Tamu Hari Ini" value={data.today} icon={Users} />
        <Kpi label="Sedang Check-in" value={data.active} icon={Clock} />
        <Kpi label="Check-out Hari Ini" value={data.checked_out} icon={LogOut} />
        <Kpi label="Ruang Data Center Hari Ini" value={data.data_center} icon={ServerCog} />
      </div>
      <div className="mt-6 grid gap-6 lg:grid-cols-3">
        <Card
          className="lg:col-span-2"
          title="Tren Check-in dan Check-out"
          action={
            <div className="flex gap-1">
              {Object.entries(periods).map(([key, label]) => (
                <Button
                  key={key}
                  variant={period === key ? 'primary' : 'ghost'}
                  aria-pressed={period === key}
                  onClick={() => setPeriod(key as keyof typeof periods)}
                >
                  {label}
                </Button>
              ))}
            </div>
          }
        >
          <Trend trend={data.trend} />
        </Card>
        <Card title="Komposisi Kategori" description="Berdasarkan check-in hari ini">
          <Composition data={data} />
        </Card>
      </div>
      {can(user, 'visitor:view') && <ActiveVisitors />}
    </>
  )
}

function Kpi({ label, value, icon: Icon }: { label: string; value: number; icon: typeof Users }) {
  return (
    <Card>
      <div className="flex items-center justify-between gap-3">
        <p className="text-muted">{label}</p>
        <span className="grid size-10 place-items-center rounded-lg bg-info-soft text-primary">
          <Icon size={20} strokeWidth={1.75} aria-hidden />
        </span>
      </div>
      <p className="mt-2 text-3xl/9 font-bold tabular-nums">{value}</p>
    </Card>
  )
}

function Trend({ trend }: { trend: Dashboard['trend'] }) {
  const total = (key: 'check_in' | 'check_out') => trend.reduce((sum, point) => sum + point[key], 0)
  return (
    <>
      <div className="mb-3 flex flex-wrap gap-4 text-xs">
        <Legend color="var(--color-accent)" label={`Check-in: ${total('check_in')}`} />
        <Legend color="var(--color-chart-muted)" label={`Check-out: ${total('check_out')}`} />
      </div>
      <ResponsiveContainer width="100%" height={280}>
        <AreaChart data={trend} margin={{ left: -24, right: 8 }}>
          <CartesianGrid vertical={false} stroke="var(--color-line)" />
          <XAxis dataKey="label" tickFormatter={formatBucket} tickLine={false} axisLine={false} fontSize={12} minTickGap={24} />
          <YAxis allowDecimals={false} domain={[0, 'auto']} tickLine={false} axisLine={false} fontSize={12} />
          <Tooltip labelFormatter={(label) => formatBucket(String(label))} />
          <Area type="monotone" dataKey="check_in" name="Check-in" stroke="var(--color-accent)" fill="var(--color-accent)" fillOpacity={0.12} strokeWidth={2} isAnimationActive={false} />
          <Area type="monotone" dataKey="check_out" name="Check-out" stroke="var(--color-chart-muted)" fill="none" strokeWidth={2} isAnimationActive={false} />
        </AreaChart>
      </ResponsiveContainer>
    </>
  )
}

function Composition({ data }: { data: Dashboard }) {
  const slices = (Object.keys(categoryLabels) as Category[]).map((category) => ({
    category,
    name: categoryLabels[category],
    value: data[category],
  }))
  if (data.today === 0) return <p className="py-10 text-center text-muted">Belum ada tamu hari ini.</p>
  return (
    <>
      <ResponsiveContainer width="100%" height={180}>
        <PieChart>
          <Pie data={slices} dataKey="value" nameKey="name" innerRadius={55} outerRadius={80} isAnimationActive={false}>
            {slices.map(({ category }) => (
              <Slice key={category} fill={categoryColors[category]} />
            ))}
          </Pie>
          <Tooltip />
        </PieChart>
      </ResponsiveContainer>
      <ul className="mt-4 space-y-2">
        {slices.map(({ category, name, value }) => (
          <li key={category} className="flex items-center justify-between rounded-lg bg-canvas px-3 py-2">
            <Legend color={categoryColors[category]} label={name} />
            <span className="font-semibold tabular-nums">
              {value} ({Math.round((value / data.today) * 100)}%)
            </span>
          </li>
        ))}
      </ul>
    </>
  )
}

function Legend({ color, label }: { color: string; label: string }) {
  return (
    <span className="flex items-center gap-2">
      <span aria-hidden className="size-2.5 rounded-full" style={{ background: color }} />
      {label}
    </span>
  )
}

function ActiveVisitors() {
  const resource = useResource('active', (signal) =>
    api<List<VisitSummary>>('POST', '/visits/search', { status: 'checked_in', limit: 10 }, signal),
  )
  return (
    <Card className="mt-6" title="Tamu yang Masih Check-in" description="10 kunjungan terbaru">
      <DataTable
        label="Tamu yang masih check-in"
        headers={['Nama', 'Kategori', 'Perusahaan', 'PIC', 'Jam Masuk', 'Durasi']}
        resource={resource}
        empty="Tidak ada tamu yang sedang check-in."
        row={(visit) => (
          <>
            <Cell className="font-semibold">{visit.name}</Cell>
            <Cell>
              <CategoryBadge category={visit.category} />
            </Cell>
            <Cell>{visit.company || '-'}</Cell>
            <Cell>{visit.host}</Cell>
            <Cell className="whitespace-nowrap">{formatDateTime(visit.checked_in_at)}</Cell>
            <Cell className="whitespace-nowrap">{formatDuration(visit.checked_in_at, null)}</Cell>
          </>
        )}
      />
    </Card>
  )
}
