export interface ApiError extends Error {
  status: number
  fieldErrors: { field: string | null; message: string }[]
}

/** Where the API is, and whether to send the sign-in cookie. The app talks
 *  to its own server. A form embedded on another site points at the server
 *  the script came from and sends no cookie: it has no sign-in there, and a
 *  browser refuses a cookie-carrying request to an API open to every site. */
export const apiConfig: { base: string; credentials: RequestCredentials } = { base: '/api', credentials: 'include' }

/** The language the app has settled on, sent on every call as X-Language so
 *  the server answers with the same words the person is reading. Held here
 *  rather than read from the language module, so the API and that module do
 *  not depend on each other: whoever settles the language tells the API. Blank
 *  means not told, which the server leaves to the browser. */
export const languageHeader: { code: string } = { code: '' }

/** The headers one call carries: the body's type when there is a body, and
 *  the language the app reads when it has one. */
function headersFor(body: unknown): Record<string, string> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (languageHeader.code) headers['X-Language'] = languageHeader.code
  return headers
}

/** The headers a form-data upload carries: the language, when there is one.
 *  The browser sets the body's type itself. */
export const languageHeaders = () => headersFor(undefined)

/** Puts what the server says into the language being read, once one that
 *  isn't English is in use. */
export const serverWords: { say: (text: string) => string } = { say: (text) => text }

/** Why a request was refused, for the person to read. */
export function refusal(payload: { reason?: string; errors?: ApiError['fieldErrors'] } | null, fallback: string): ApiError {
  const errors = (payload?.errors ?? []).map((one) => ({ ...one, message: serverWords.say(one.message) }))
  // Several problems are one reason, joined, so it is made of theirs.
  const said = payload?.errors?.length && payload.reason === payload.errors.map((one) => one.message).join('; ')
    ? errors.map((one) => one.message).join('; ')
    : serverWords.say(payload?.reason ?? fallback)
  const error = new Error(said) as ApiError
  error.fieldErrors = errors
  return error
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${apiConfig.base}${path}`, {
    method,
    credentials: apiConfig.credentials,
    headers: headersFor(body),
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const text = await res.text()
  const payload = text ? JSON.parse(text) : null
  if (!res.ok) {
    const error = refusal(payload, res.statusText)
    error.status = res.status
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
    headers: headersFor(body),
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const payload = await res.json().catch(() => null)
    const error = refusal(payload, res.statusText)
    error.status = res.status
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
