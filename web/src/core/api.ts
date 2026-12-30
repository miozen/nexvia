export interface SessionInfo {
  username: string
  role: 'superadmin' | 'operator' | 'readonly'
  csrf_token: string
}

export type ApiErrorKind = 'auth_fail' | 'session_expired' | 'forbidden' | 'network' | 'validation' | 'server'

export class ApiError extends Error {
  status: number
  kind: ApiErrorKind
  rawMessage: string

  constructor(status: number, kind: ApiErrorKind, userMessage: string, rawMessage = '') {
    super(userMessage)
    this.name = 'ApiError'
    this.status = status
    this.kind = kind
    this.rawMessage = rawMessage || userMessage
  }
}

let csrfToken = ''
let sessionExpiredHandler: ((reason: string) => void) | null = null

export function setCSRFToken(token: string) {
  csrfToken = token
}

export function setSessionExpiredHandler(fn: ((reason: string) => void) | null) {
  sessionExpiredHandler = fn
}

const AUTH_NON_SESSION_PATHS = [
  '/api/v1/auth/login',
  '/api/v1/auth/change-password',
  '/api/v1/init/',
  '/api/v1/config/trial-confirm',
  '/api/v1/config/confirm',
]

function isNonSessionAuthPath(path: string): boolean {
  return AUTH_NON_SESSION_PATHS.some((prefix) => path.startsWith(prefix))
}

export function translateApiError(raw: string, status = 0): string {
  const s = (raw || '').trim()
  const lower = s.toLowerCase()
  if (!s && status === 0) return '无法连接到设备管理服务，请检查网络或管理口连接后重试'
  if (lower.includes('totp_required')) return '该账号已启用两步验证，请填写验证码或一次性恢复码'
  if (lower.includes('invalid_totp_code')) return '验证码不正确或已启用两步验证'
  if (lower.includes('invalid_current_password')) return '当前密码校验未通过'
  if (lower.includes('control_plane_unavailable')) return '系统控制服务暂不可用，请稍后重试或检查系统服务状态'
  if (
    lower.includes('invalid_credentials') ||
    lower.includes('invalid credentials') ||
    lower.includes('invalid username or password')
  ) {
    return '用户名、密码或两步验证码错误，请核对后重试'
  }
  if (lower.includes('reauth') || lower.includes('current password') || lower.includes('wrong password')) {
    return '当前登录密码校验未通过，请重新输入'
  }
  if (lower.includes('csrf')) return '安全校验令牌已失效，请刷新页面后重试'
  if (lower.includes('optional_operation_disabled')) {
    return '当前基础版按安全门禁暂未开放可选应用安装与写操作（仅允许只读查询与安全预检）'
  }
  if (lower.includes('forbidden') || status === 403) {
    return '当前账号权限不足，无法执行此操作'
  }
  if (lower.includes('unauthorized') || status === 401) {
    return '登录状态已失效，请重新登录'
  }
  if (lower.includes('rate limit') || status === 429) {
    return '操作过于频繁，请稍后再试'
  }
  if (lower.includes('failed to fetch') || lower.includes('networkerror') || lower.includes('load failed')) {
    return '网络连接中断，无法访问设备管理服务，请检查网线或管理地址'
  }
  if (status === 0 && lower.includes('aborted')) return '请求已取消'
  if (status >= 500) {
    return s ? `系统执行异常（HTTP ${status}）：${s}` : `系统内部异常（HTTP ${status}），请查看系统日志`
  }
  return s || (status ? `请求失败（HTTP ${status}）` : '操作失败，请稍后重试')
}

export function formatErrorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message
  if (err instanceof Error) return translateApiError(err.message)
  return translateApiError(String(err || ''))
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

  let resp: Response
  try {
    resp = await fetch(path, {
      ...init,
      headers,
      credentials: 'same-origin',
    })
  } catch (e: any) {
    if (e?.name === 'AbortError') {
      throw e
    }
    throw new ApiError(0, 'network', translateApiError(e?.message || '', 0), e?.message || '')
  }

  const text = await resp.text()
  let data: any = null
  if (text.trim() !== '') {
    try {
      data = JSON.parse(text)
    } catch {
      if (!resp.ok) {
        const raw = `HTTP ${resp.status}: ${text.slice(0, 120)}`
        throw new ApiError(resp.status, resp.status >= 500 ? 'server' : 'validation', translateApiError(raw, resp.status), raw)
      }
      throw new ApiError(resp.status, 'server', `接口返回格式异常（HTTP ${resp.status}）`, text.slice(0, 120))
    }
  } else if (resp.ok) {
    throw new ApiError(resp.status, 'server', `接口返回空响应（HTTP ${resp.status}）`)
  }

  if (!resp.ok) {
    const raw = String(data?.error || `HTTP ${resp.status}`)
    if (resp.status === 401) {
      if (isNonSessionAuthPath(path)) {
        throw new ApiError(401, 'auth_fail', translateApiError(raw, 401), raw)
      }
      const msg = '登录会话已过期，请重新登录'
      if (sessionExpiredHandler) {
        sessionExpiredHandler(msg)
      }
      throw new ApiError(401, 'session_expired', msg, raw)
    }
    if (resp.status === 403) {
      throw new ApiError(403, 'forbidden', translateApiError(raw, 403), raw)
    }
    const kind: ApiErrorKind = resp.status >= 500 ? 'server' : 'validation'
    throw new ApiError(resp.status, kind, translateApiError(raw, resp.status), raw)
  }

  return data as T
}

/**
 * Guards async reads against stale responses overwriting newer state (UI-G12).
 * Cancels previous in-flight request via AbortController and tracks monotonic seq.
 */
export function createLatestRequester() {
  let seq = 0
  let ctrl: AbortController | null = null

  return {
    async run<T>(fn: (signal: AbortSignal) => Promise<T>): Promise<{ stale: boolean; data?: T }> {
      if (ctrl) ctrl.abort()
      ctrl = new AbortController()
      const mySeq = ++seq
      const signal = ctrl.signal
      try {
        const data = await fn(signal)
        if (mySeq !== seq) return { stale: true }
        return { stale: false, data }
      } catch (e: any) {
        if (e?.name === 'AbortError' || mySeq !== seq) {
          return { stale: true }
        }
        throw e
      }
    },
    cancel() {
      seq++
      if (ctrl) {
        ctrl.abort()
        ctrl = null
      }
    },
  }
}

/**
 * Prevents duplicate concurrent write submissions for the same logical key.
 */
export function createSubmitLock() {
  const inflight = new Set<string>()
  return {
    isBusy(key = 'default'): boolean {
      return inflight.has(key)
    },
    async run<T>(key: string, fn: () => Promise<T>): Promise<T | undefined> {
      if (inflight.has(key)) return undefined
      inflight.add(key)
      try {
        return await fn()
      } finally {
        inflight.delete(key)
      }
    },
  }
}
