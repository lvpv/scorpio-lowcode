import { afterEach, describe, expect, it, vi } from 'vitest'
import { login, changePassword } from './governance'
import {
  ApiError,
  apiRequest,
  buildQuery,
  readCookie,
  setAuthFailureHandler,
} from './http'
import { changePasswordPayload, loginPayload } from './payloads'

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

afterEach(() => {
  document.cookie = 'scorpio_csrf=; expires=Thu, 01 Jan 1970 00:00:00 GMT'
  setAuthFailureHandler(null)
  vi.unstubAllGlobals()
})

describe('cookie 与请求体', () => {
  it('读取 CSRF cookie，不发明没有的值', () => {
    expect(readCookie('scorpio_csrf', 'a=1; scorpio_csrf=abc%2F1')).toBe('abc/1')
    expect(readCookie('scorpio_csrf', 'a=1')).toBeNull()
  })

  it('登录体只有 username 和 password，令牌只放在头里', async () => {
    document.cookie = 'scorpio_csrf=token-1'
    const calls: RequestInit[] = []
    vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
      calls.push(init ?? {})
      return jsonResponse(200, {
        subjectType: 'platform_account',
        subjectId: 'p1',
        mustChangePassword: true,
        tenantId: null,
        currentTenantId: null,
      })
    })
    await login('ada', 'secret')
    const init = calls[0]
    expect(init?.credentials).toBe('include')
    expect(JSON.parse(String(init?.body))).toEqual({ username: 'ada', password: 'secret' })
    expect(Object.keys(loginPayload('ada', 'secret')).sort()).toEqual(['password', 'username'])
    expect(String(init?.body)).not.toContain('token')
    expect(new Headers(init?.headers).get('X-CSRF-Token')).toBe('token-1')
  })

  it('没有 CSRF cookie 时不编造请求头', async () => {
    const calls: RequestInit[] = []
    vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
      calls.push(init ?? {})
      return jsonResponse(200, {})
    })
    await apiRequest('/auth/logout', { method: 'POST' })
    expect(new Headers(calls[0]?.headers).get('X-CSRF-Token')).toBeNull()
  })

  it('GET 不带 CSRF 头', async () => {
    document.cookie = 'scorpio_csrf=token-1'
    const calls: RequestInit[] = []
    vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
      calls.push(init ?? {})
      return jsonResponse(200, {})
    })
    await apiRequest('/auth/session')
    expect(new Headers(calls[0]?.headers).get('X-CSRF-Token')).toBeNull()
  })

  it('改口令体只有 newPassword', async () => {
    document.cookie = 'scorpio_csrf=token-1'
    const calls: { url: string; init?: RequestInit }[] = []
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      calls.push({ url, init })
      return new Response('', { status: 200 })
    })
    await changePassword('next-secret')
    expect(calls[0]?.url).toBe('/api/v1/auth/change-password')
    expect(JSON.parse(String(calls[0]?.init?.body))).toEqual({ newPassword: 'next-secret' })
    expect(Object.keys(changePasswordPayload('next-secret'))).toEqual(['newPassword'])
  })

  it('分页查询使用 page 和 pageSize', () => {
    expect(buildQuery({ page: 2, pageSize: 20, empty: '' })).toBe('?page=2&pageSize=20')
  })

  it('登录失败不触发会话跳转', async () => {
    const seen: string[] = []
    setAuthFailureHandler((error) => seen.push(error.code))
    vi.stubGlobal('fetch', async () =>
      jsonResponse(401, { error: { code: 'LOGIN_FAILED', message: '登录没有成功。', details: [] } }),
    )
    await expect(login('ada', 'nope')).rejects.toBeInstanceOf(ApiError)
    expect(seen).toEqual([])
  })

  it('写操作会话过期会通知，读取过期不把刚才的操作说成失败', async () => {
    const seen: string[] = []
    setAuthFailureHandler((_error, info) => seen.push(info.intent))
    vi.stubGlobal('fetch', async () =>
      jsonResponse(401, { error: { code: 'SESSION_EXPIRED', message: '会话已过期。', details: [] } }),
    )
    await expect(apiRequest('/platform/tenants', { intent: 'probe' })).rejects.toBeInstanceOf(ApiError)
    await expect(
      apiRequest('/platform/tenants', { method: 'POST', body: { name: '甲' }, intent: 'action' }),
    ).rejects.toBeInstanceOf(ApiError)
    expect(seen).toEqual(['action'])
  })

  it('CSRF 防护失败只重试一次，成功后不再抛出', async () => {
    let calls = 0
    vi.stubGlobal('fetch', async () => {
      calls += 1
      if (calls === 1) {
        document.cookie = 'scorpio_csrf=fresh'
        return jsonResponse(403, {
          error: { code: 'CSRF_REJECTED', message: 'rejected', details: [] },
        })
      }
      return jsonResponse(200, { id: 't1' })
    })
    const seen: string[] = []
    setAuthFailureHandler((error) => seen.push(error.code))
    await expect(apiRequest('/platform/tenants', { method: 'POST', body: { name: '甲' } })).resolves.toEqual({
      id: 't1',
    })
    expect(calls).toBe(2)
    expect(seen).toEqual([])
  })
})
