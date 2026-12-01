export const API_ROOT = '/api/v1'
export const CSRF_COOKIE = 'scorpio_csrf'
export const CSRF_HEADER = 'X-CSRF-Token'

/**
 * Cookie 会话的实现防护码。正式 19 没有把它列为推荐错误码。
 * 只在客户端重试一次，不据此写产品规则。
 */
const IMPLEMENTATION_CSRF_CODE = 'CSRF_REJECTED'

export type RequestIntent = 'probe' | 'action'

export type ApiRequestOptions = {
  method?: string
  body?: unknown
  query?: Record<string, string | number | null | undefined>
  intent?: RequestIntent
  csrfRetried?: boolean
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: unknown[]

  constructor(status: number, code: string, message: string, details: unknown[]) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }
}

export type AuthFailureHandler = (
  error: ApiError,
  info: { path: string; intent: RequestIntent },
) => void

let authFailureHandler: AuthFailureHandler | null = null

export function setAuthFailureHandler(handler: AuthFailureHandler | null) {
  authFailureHandler = handler
}

export function readCookie(name: string, cookieSource = document.cookie): string | null {
  for (const part of cookieSource.split(';')) {
    const separator = part.indexOf('=')
    if (separator === -1) continue
    const key = part.slice(0, separator).trim()
    if (key !== name) continue
    return decodeURIComponent(part.slice(separator + 1).trim())
  }
  return null
}

export function isUnsafeMethod(method: string): boolean {
  return !['GET', 'HEAD', 'OPTIONS'].includes(method.toUpperCase())
}

export function buildQuery(
  query?: Record<string, string | number | null | undefined>,
): string {
  if (!query) return ''
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null || value === '') continue
    params.set(key, String(value))
  }
  const text = params.toString()
  return text ? `?${text}` : ''
}

function isSessionFailure(error: ApiError): boolean {
  return (
    error.status === 401 ||
    error.code === 'SESSION_EXPIRED' ||
    error.code === 'UNAUTHENTICATED'
  )
}

function notify(error: ApiError, path: string, intent: RequestIntent) {
  if (path === '/auth/login') return
  const shouldNotify =
    error.code === 'MUST_CHANGE_PASSWORD' || (intent === 'action' && isSessionFailure(error))
  if (!shouldNotify) return
  authFailureHandler?.(error, { path, intent })
}

async function readError(response: Response): Promise<ApiError> {
  let payload: unknown
  try {
    payload = await response.json()
  } catch {
    return new ApiError(response.status, 'RESPONSE_SHAPE', '操作没有成功。', [])
  }
  const error =
    payload && typeof payload === 'object'
      ? (payload as { error?: unknown }).error
      : undefined
  if (!error || typeof error !== 'object') {
    return new ApiError(response.status, 'RESPONSE_SHAPE', '操作没有成功。', [])
  }
  const record = error as { code?: unknown; message?: unknown; details?: unknown }
  const code = typeof record.code === 'string' && record.code ? record.code : 'RESPONSE_SHAPE'
  const message =
    typeof record.message === 'string' && record.message.trim()
      ? record.message
      : '操作没有成功。'
  const details = Array.isArray(record.details) ? record.details : []
  return new ApiError(response.status, code, message, details)
}

export async function apiRequest<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
  const method = (options.method ?? 'GET').toUpperCase()
  const headers = new Headers()
  let body: string | undefined
  if (options.body !== undefined) {
    headers.set('Content-Type', 'application/json')
    body = JSON.stringify(options.body)
  }
  if (isUnsafeMethod(method)) {
    const csrf = readCookie(CSRF_COOKIE)
    if (csrf) headers.set(CSRF_HEADER, csrf)
  }
  const response = await fetch(`${API_ROOT}${path}${buildQuery(options.query)}`, {
    method,
    headers,
    body,
    credentials: 'include',
  })
  if (!response.ok) {
    const error = await readError(response)
    if (
      error.code === IMPLEMENTATION_CSRF_CODE &&
      !options.csrfRetried &&
      isUnsafeMethod(method)
    ) {
      return apiRequest<T>(path, { ...options, csrfRetried: true })
    }
    notify(error, path, options.intent ?? 'action')
    throw error
  }
  if (response.status === 204) return undefined as T
  const text = await response.text()
  if (!text) return undefined as T
  try {
    return JSON.parse(text) as T
  } catch {
    throw new ApiError(response.status, 'RESPONSE_SHAPE', '响应不是 JSON。', [])
  }
}
