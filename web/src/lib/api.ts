type ErrorBody = { code: string; message: string; fields?: Record<string, string> }

export const UNAUTHORIZED = 'vg:unauthorized'

export class ApiError extends Error {
  status: number
  code: string
  fields: Record<string, string>

  constructor(status: number, body: ErrorBody) {
    super(body.message)
    this.status = status
    this.code = body.code
    this.fields = body.fields ?? {}
  }
}

const unknownError = { code: 'unknown', message: 'Terjadi kesalahan pada server. Coba lagi.' }

async function request(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<Response> {
  const isForm = body instanceof FormData
  let response: Response
  try {
    response = await fetch(`/api${path}`, {
      method,
      signal,
      headers: body === undefined || isForm ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : isForm ? body : JSON.stringify(body),
    })
  } catch (error) {
    if (signal?.aborted) throw error
    throw new ApiError(0, { code: 'network', message: 'Server tidak dapat dihubungi. Periksa koneksi lalu coba lagi.' })
  }
  if (response.ok) return response
  const data = await response.json().catch(() => null)
  signal?.throwIfAborted()
  if (response.status === 401 && path !== '/login') window.dispatchEvent(new Event(UNAUTHORIZED))
  throw new ApiError(response.status, data?.error ?? unknownError)
}

export async function api<T>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  const response = await request(method, path, body, signal)
  if (response.status === 204) return undefined as T
  try {
    return (await response.json()) as T
  } catch {
    signal?.throwIfAborted()
    throw new ApiError(response.status, unknownError)
  }
}

export async function download(path: string, body: unknown, filename: string) {
  const response = await request('POST', path, body)
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 10_000)
}

export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) return error
  return new ApiError(0, { code: 'unknown', message: 'Terjadi kesalahan. Muat ulang halaman.' })
}
