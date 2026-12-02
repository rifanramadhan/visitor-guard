import { Download, Search } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { useLocation, useSearchParams } from 'react-router'
import { useAuth } from '../../app/AuthProvider'
import { Alert } from '../../components/Alert'
import { CategoryBadge, StatusBadge } from '../../components/Badge'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Cell, DataTable, PAGE_SIZE } from '../../components/DataTable'
import { PageHeader } from '../../components/PageHeader'
import { api, download, toApiError } from '../../lib/api'
import { formatDateTime } from '../../lib/format'
import { categoryLabels, statusLabels } from '../../lib/labels'
import { can, type List, type VisitSummary } from '../../lib/types'
import { useResource } from '../../lib/useResource'
import { VisitDrawer } from './VisitDrawer'

export function VisitorsPage() {
  const { user } = useAuth()
  const location = useLocation()
  const [params, setParams] = useSearchParams()
  const [query, setQuery] = useState<string>(location.state?.query ?? '')
  const [exportError, setExportError] = useState('')

  useEffect(() => {
    if (location.state?.query !== undefined) setQuery(location.state.query)
  }, [location.key])

  const page = Math.max(1, Number(params.get('page')) || 1)
  const filter = { query, category: params.get('category') ?? '', status: params.get('status') ?? '' }
  const resource = useResource(JSON.stringify([filter, page]), (signal) =>
    api<List<VisitSummary>>('POST', '/visits/search', { ...filter, page, limit: PAGE_SIZE }, signal),
  )

  function update(changes: Record<string, string>) {
    setParams((current) => {
      for (const [key, value] of Object.entries(changes)) value ? current.set(key, value) : current.delete(key)
      return current
    })
  }

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setQuery(String(new FormData(event.currentTarget).get('query')))
    update({ page: '' })
  }

  async function exportFile() {
    setExportError('')
    try {
      await download('/visits/export', filter, 'daftar-tamu.csv')
    } catch (reason) {
      setExportError(toApiError(reason).message)
    }
  }

  const selected = Number(params.get('id'))
  return (
    <>
      <PageHeader title="Daftar Tamu" description="Riwayat kunjungan dan akses fasilitas.">
        {can(user, 'visitor:export') && (
          <Button variant="secondary" onClick={exportFile}>
            <Download size={20} strokeWidth={1.75} aria-hidden />
            Export CSV
          </Button>
        )}
      </PageHeader>
      {exportError && <Alert title="Export gagal" message={exportError} />}
      <div className="my-4 flex flex-wrap gap-2">
        {Object.entries({ '': 'Semua', ...categoryLabels }).map(([key, label]) => (
          <Button
            key={key}
            variant={filter.category === key ? 'primary' : 'secondary'}
            aria-pressed={filter.category === key}
            onClick={() => update({ category: key, page: '' })}
          >
            {label}
          </Button>
        ))}
      </div>
      <Card>
        <div className="mb-4 flex flex-wrap gap-3">
          <form key={query} role="search" onSubmit={search} className="flex min-w-0 flex-1 gap-2">
            <input
              name="query"
              defaultValue={query}
              aria-label="Cari di daftar tamu"
              autoComplete="off"
              placeholder="Nama, perusahaan, atau nomor identitas"
              className="h-11 min-w-0 flex-1 rounded-lg border border-line px-3 lg:h-10"
            />
            <Button type="submit" variant="secondary" aria-label="Cari">
              <Search size={20} strokeWidth={1.75} aria-hidden />
            </Button>
          </form>
          <select
            aria-label="Filter status"
            value={filter.status}
            onChange={(event) => update({ status: event.target.value, page: '' })}
            className="h-11 rounded-lg border border-line bg-surface px-3 lg:h-10"
          >
            <option value="">Semua Status</option>
            {Object.entries(statusLabels).map(([key, label]) => (
              <option key={key} value={key}>
                {label}
              </option>
            ))}
          </select>
        </div>
        <DataTable
          label="Daftar tamu"
          headers={['Nama', 'Nomor Identitas', 'Kategori', 'Perusahaan', 'PIC', 'Check-in', 'Status', 'Aksi']}
          resource={resource}
          empty="Tidak ada kunjungan yang cocok."
          page={page}
          onPage={(next) => update({ page: String(next) })}
          row={(visit) => (
            <>
              <Cell className="font-semibold">{visit.name}</Cell>
              <Cell className="whitespace-nowrap tabular-nums">
                {visit.document_type.toUpperCase()} {visit.identity_number}
              </Cell>
              <Cell>
                <CategoryBadge category={visit.category} />
              </Cell>
              <Cell>{visit.company || '-'}</Cell>
              <Cell>{visit.host}</Cell>
              <Cell className="whitespace-nowrap">{formatDateTime(visit.checked_in_at)}</Cell>
              <Cell>
                <StatusBadge status={visit.status} />
              </Cell>
              <Cell>
                <Button variant="ghost" aria-label={`Detail ${visit.name}`} onClick={() => update({ id: String(visit.id) })}>
                  Detail
                </Button>
              </Cell>
            </>
          )}
        />
      </Card>
      {selected > 0 && (
        <VisitDrawer key={selected} id={selected} onClose={() => update({ id: '' })} onChange={resource.reload} />
      )}
    </>
  )
}
