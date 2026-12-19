export interface ApiError extends Error {
  status: number
  fieldErrors: { field: string | null; message: string }[]
}

/** Where the API is, and whether to send the sign-in cookie. The app talks
 *  to its own server. A form embedded on another site points at the server
 *  the script came from and sends no cookie: it has no sign-in there, and a
 *  browser refuses a cookie-carrying request to an API open to every site. */
export const apiConfig: { base: string; credentials: RequestCredentials } = { base: '/api', credentials: 'include' }

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${apiConfig.base}${path}`, {
    method,
    credentials: apiConfig.credentials,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const text = await res.text()
  const payload = text ? JSON.parse(text) : null
  if (!res.ok) {
    const error = new Error(payload?.reason ?? res.statusText) as ApiError
    error.status = res.status
    error.fieldErrors = payload?.errors ?? []
    throw error
  }
  return payload as T
}

/** Sends a request and saves what comes back as a file, named by the
 *  server where it says, else by fallback. */
async function download(method: string, path: string, body: unknown, fallback: string) {
  const res = await fetch(`${apiConfig.base}${path}`, {
    method,
    credentials: apiConfig.credentials,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const payload = await res.json().catch(() => null)
    const error = new Error(payload?.reason ?? res.statusText) as ApiError
    error.status = res.status
    error.fieldErrors = payload?.errors ?? []
    throw error
  }
  const named = /filename\*?=(?:utf-8'')?"?([^";]+)"?/i.exec(res.headers.get('Content-Disposition') ?? '')?.[1]
  const link = document.createElement('a')
  link.href = URL.createObjectURL(await res.blob())
  link.download = named ? decodeURIComponent(named) : fallback
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}

export const api = {
  download,
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
  patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
  put: <T>(path: string, body: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string) => request<T>('DELETE', path),
}
