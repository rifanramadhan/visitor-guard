import { useSearchParams } from 'react-router'
import { Card } from '../../components/Card'
import { Cell, DataTable, PAGE_SIZE } from '../../components/DataTable'
import { PageHeader } from '../../components/PageHeader'
import { api } from '../../lib/api'
import { formatDateTime } from '../../lib/format'
import { auditActionLabels, auditEntityLabels } from '../../lib/labels'
import type { AuditLog, List } from '../../lib/types'
import { useResource } from '../../lib/useResource'

export function AuditPage() {
  const [params, setParams] = useSearchParams()
  const page = Math.max(1, Number(params.get('page')) || 1)
  const filter = { action: params.get('action') ?? '', entity: params.get('entity') ?? '' }
  const search = new URLSearchParams({ ...filter, page: String(page), limit: String(PAGE_SIZE) }).toString()
  const resource = useResource(search, (signal) => api<List<AuditLog>>('GET', `/audit?${search}`, undefined, signal))

  return (
    <>
      <PageHeader title="Audit Log" description="Riwayat aktivitas pengguna. Data ini tidak dapat diubah dari aplikasi." />
      <Card>
        <div className="mb-4 flex flex-wrap gap-3">
          <Filter
            label="Filter aksi"
            all="Semua Aksi"
            value={filter.action}
            options={auditActionLabels}
            onChange={(action) => setParams({ ...filter, action })}
          />
          <Filter
            label="Filter data"
            all="Semua Data"
            value={filter.entity}
            options={auditEntityLabels}
            onChange={(entity) => setParams({ ...filter, entity })}
          />
        </div>
        <DataTable
          label="Audit log"
          headers={['Waktu', 'Pelaku', 'Aksi', 'Data', 'IP']}
          resource={resource}
          empty="Tidak ada aktivitas yang cocok."
          page={page}
          onPage={(next) => setParams({ ...filter, page: String(next) })}
          row={(log) => (
            <>
              <Cell className="whitespace-nowrap">{formatDateTime(log.created_at)}</Cell>
              <Cell className="font-semibold">{log.actor || '-'}</Cell>
              <Cell>{auditActionLabels[log.action] ?? log.action}</Cell>
              <Cell>
                {auditEntityLabels[log.entity] ?? log.entity}
                {log.entity_id !== null && ` #${log.entity_id}`}
              </Cell>
              <Cell>{log.ip}</Cell>
            </>
          )}
        />
      </Card>
    </>
  )
}

type FilterProps = {
  label: string
  all: string
  value: string
  options: Record<string, string>
  onChange: (value: string) => void
}

function Filter({ label, all, value, options, onChange }: FilterProps) {
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(event) => onChange(event.target.value)}
      className="h-11 rounded-lg border border-line bg-surface px-3 lg:h-10"
    >
      <option value="">{all}</option>
      {Object.entries(options).map(([key, text]) => (
        <option key={key} value={key}>
          {text}
        </option>
      ))}
    </select>
  )
}
