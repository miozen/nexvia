export interface SessionInfo {
  username: string
  role: 'superadmin' | 'operator' | 'readonly'
  csrf_token: string
}

let csrfToken = ''

export function setCSRFToken(token: string) {
  csrfToken = token
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers || {})
  if (!headers.has('Content-Type') && init.body) {
    headers.set('Content-Type', 'application/json')
  }
  const method = (init.method || 'GET').toUpperCase()
  if (method !== 'GET' && method !== 'HEAD' && csrfToken) {
    headers.set('X-CSRF-Token', csrfToken)
  }
  const resp = await fetch(path, {
    ...init,
    headers,
    credentials: 'same-origin',
  })
  const data = await resp.json().catch(() => ({}))
  if (!resp.ok) {
    throw new Error(data.error || `HTTP ${resp.status}`)
  }
  return data as T
}
