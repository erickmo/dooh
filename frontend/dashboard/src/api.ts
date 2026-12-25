import { clearToken, getToken, loginPath } from './auth'
import { t } from './i18n'

export type Method = 'GET' | 'POST' | 'PUT' | 'DELETE'

const READ_TIMEOUT_MS = 20000

// A failed call. fields holds per-field messages from a 422 (field name → message).
export class ApiError extends Error {
  status: number
  fields: Record<string, string>

  constructor(status: number, message: string, fields: Record<string, string> = {}) {
    super(message)
    this.status = status
    this.fields = fields
  }
}

export function errorText(e: unknown): string {
  return e instanceof Error ? e.message : t('Something went wrong.')
}

function parse(text: string): unknown {
  try {
    return text ? JSON.parse(text) : undefined
  } catch {
    return undefined // not JSON (for example a proxy error page)
  }
}

// Calls the API with the saved token. A 401 clears the token and opens the sign-in page.
export async function api<T>(method: Method, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  // a form (with a picture) goes as it is: the browser sets its multipart type. Other bodies are JSON.
  let payload: BodyInit | undefined
  if (body instanceof FormData) {
    payload = body
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }

  // Reads give up after READ_TIMEOUT_MS, so a stalled server cannot leave a page loading forever.
  // Writes have no limit: a timeout could report a failure for a save that went through.
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers,
      body: payload,
      signal: method === 'GET' ? AbortSignal.timeout(READ_TIMEOUT_MS) : undefined,
    })
  } catch {
    throw new ApiError(0, t('Cannot reach the server. Check the connection and try again.'))
  }
  if (res.status === 401 && path !== '/login' && !path.startsWith('/passkey/')) {
    clearToken()
    window.location.assign(loginPath(window.location.pathname + window.location.search))
    throw new ApiError(401, t('Your session has ended. Sign in again.'))
  }
  const data = parse(await res.text())
  if (!res.ok) {
    const err = (data ?? {}) as { error?: string; fields?: Record<string, string> }
    // A client switched off while signed in: sign out and show the reason on the sign-in page.
    if (res.status === 403 && err.error?.startsWith('This client is turned off')) {
      clearToken()
      window.location.assign('/login?off=1')
    }
    // The server writes its messages in English. One that has a dictionary entry is shown in the person's language;
    // any other stays as the server wrote it.
    throw new ApiError(res.status, err.error ? t(err.error) : t('Request failed ({status}).', { status: res.status }), err.fields ?? {})
  }
  return data as T
}
