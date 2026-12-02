import type { ReactNode } from 'react'
import type { List } from '../lib/types'
import type { Resource } from '../lib/useResource'
import { Alert } from './Alert'
import { Button } from './Button'

export const PAGE_SIZE = 10

type Props<T> = {
  label: string
  headers: string[]
  resource: Resource<List<T>>
  empty: string
  page?: number
  onPage?: (page: number) => void
  row: (item: T) => ReactNode
}

export function DataTable<T extends { id: number }>({ label, headers, resource, empty, page = 1, onPage, row }: Props<T>) {
  const { data, error, reload } = resource
  if (error)
    return (
      <div className="space-y-3">
        <Alert title="Data gagal dimuat" message={error} />
        <Button variant="secondary" onClick={reload}>
          Coba Lagi
        </Button>
      </div>
    )
  if (!data)
    return (
      <p role="status" className="py-10 text-center text-muted">
        Memuat...
      </p>
    )
  const first = data.items.length === 0 ? 0 : (page - 1) * PAGE_SIZE + 1
  return (
    <>
      <div className="overflow-x-auto">
        <table aria-label={label} className="w-full text-left">
          <thead>
            <tr className="bg-canvas text-xs text-muted">
              {headers.map((header) => (
                <th key={header} scope="col" className="px-3 py-3 font-semibold whitespace-nowrap">
                  {header}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {data.items.map((item) => (
              <tr key={item.id} className="h-14 border-t border-line">
                {row(item)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {data.items.length === 0 && <p className="py-10 text-center text-muted">{empty}</p>}
      {onPage && (
        <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
          <p className="text-xs text-muted">
            Menampilkan {first}-{first === 0 ? 0 : first + data.items.length - 1} dari {data.total}
          </p>
          <div className="flex gap-2">
            <Button variant="secondary" disabled={page <= 1} onClick={() => onPage(page - 1)}>
              Sebelumnya
            </Button>
            <Button variant="secondary" disabled={page * PAGE_SIZE >= data.total} onClick={() => onPage(page + 1)}>
              Berikutnya
            </Button>
          </div>
        </div>
      )}
    </>
  )
}

export function Cell({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <td className={`px-3 py-2 ${className}`}>{children}</td>
}
