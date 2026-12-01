import { describe, expect, it } from 'vitest'
import type { Session } from '@/api/parsers'
import { guardDecision, safeInternalPath } from './guard'

function session(mustChangePassword: boolean): Session {
  return {
    subjectType: 'platform_account',
    subjectId: 'p1',
    displayName: 'ada',
    mustChangePassword,
    tenantId: null,
    currentTenantId: null,
    tenantStatus: null,
    workEntries: { manager: false, builder: false, user: false },
  }
}

describe('路由守卫', () => {
  it('未登录去登录页，并只接受站内回跳', () => {
    expect(guardDecision('/tenants', null)).toEqual({
      type: 'redirect',
      path: '/login',
      query: { redirect: '/tenants' },
    })
    expect(guardDecision('/login', null)).toEqual({ type: 'allow' })
    expect(safeInternalPath('//evil.example')).toBeNull()
    expect(safeInternalPath('https://evil.example/tenants')).toBeNull()
    expect(safeInternalPath('/tenants?page=2')).toBe('/tenants?page=2')
  })

  it('必须改口令时不能进入后续页面，改完后不再留在改口令页', () => {
    expect(guardDecision('/tenants', session(true))).toEqual({
      type: 'redirect',
      path: '/change-password',
    })
    expect(guardDecision('/change-password', session(true))).toEqual({ type: 'allow' })
    expect(guardDecision('/change-password', session(false))).toEqual({
      type: 'redirect',
      path: '/',
    })
    expect(guardDecision('/audit-logs', session(false))).toEqual({ type: 'allow' })
  })
})
