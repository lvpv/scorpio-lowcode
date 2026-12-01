import { describe, expect, it } from 'vitest'
import { ApiError } from './http'
import { paths } from './paths'
import {
  dataScopePayload,
  grantPayload,
  isPathOrUrlShaped,
  menuPayload,
  normalizeMenuSelection,
  tenantPayload,
} from './payloads'
import {
  auditColumnKeys,
  buildOrgTree,
  flattenOrg,
  parseDataScope,
  parseItemList,
  parsePage,
  parsePortal,
  parseTenants,
} from './parsers'

describe('响应形状', () => {
  it('接受数组或 items，拒绝把 list 当成列表', () => {
    expect(parseItemList([{ id: '1' }])).toHaveLength(1)
    expect(parseItemList({ items: [{ id: '1' }] })).toHaveLength(1)
    expect(() => parseItemList({ list: [] })).toThrow(ApiError)
  })

  it('分页只认 items、page、pageSize、total', () => {
    expect(parsePage({ items: ['a'], page: 1, pageSize: 20, total: 1 }, (item) => item)).toEqual({
      items: ['a'],
      page: 1,
      pageSize: 20,
      total: 1,
    })
    expect(() => parsePage({ list: [], pageNum: 1, totalPages: 1 }, (item) => item)).toThrow(ApiError)
  })

  it('租户项必须带已写出的字段', () => {
    expect(
      parseTenants([{ id: 't1', name: '甲', status: 'active', createdAt: '2026-12-01T00:00:00Z' }]),
    ).toHaveLength(1)
    expect(() => parseTenants([{ id: 't1' }])).toThrow(ApiError)
  })

  it('组织按 parentId 组树，缺父节点时留在根上', () => {
    const tree = buildOrgTree([
      { id: 'child', parentId: 'root', name: '子' },
      { id: 'root', parentId: null, name: '根' },
      { id: 'orphan', parentId: 'missing', name: '孤' },
    ])
    expect(flattenOrg(tree).map((item) => item.name)).toEqual(['根', '子', '孤'])
  })

  it('数据范围只接受四档或 null', () => {
    expect(parseDataScope({ scope: null })).toBeNull()
    expect(parseDataScope({ scope: 'org_and_descendants' })).toBe('org_and_descendants')
    expect(() => parseDataScope({ scope: 'department' })).toThrow(ApiError)
  })

  it('门户入口使用 appId 和 pageId', () => {
    const portal = parsePortal({
      workEntries: { manager: true, builder: false, user: false },
      entries: [
        {
          appId: 'app-1',
          pageId: null,
          title: '应用',
          actions: {
            view: true,
            create: false,
            update: false,
            delete: false,
            import: false,
            export: false,
          },
        },
      ],
    })
    expect(portal.entries[0]?.pageId).toBeNull()
    expect(portal.entries[0]?.appId).toBe('app-1')
  })

  it('审计列按返回的键展示', () => {
    expect(auditColumnKeys([{ createdAt: 't', custom: 1 }])).toEqual(['createdAt', 'custom'])
  })
})

describe('已写出的请求体', () => {
  it('不附加未批准字段', () => {
    expect(tenantPayload('甲')).toEqual({ name: '甲' })
    expect(grantPayload('p1')).toEqual({ platformAccountId: 'p1' })
    expect(dataScopePayload('self')).toEqual({ scope: 'self' })
    expect(menuPayload(['portal'])).toEqual({ menuKeys: ['portal'] })
  })

  it('菜单键拒绝地址和路径', () => {
    expect(isPathOrUrlShaped('roles')).toBe(false)
    expect(isPathOrUrlShaped('/admin')).toBe(true)
    expect(isPathOrUrlShaped('https://example.test')).toBe(true)
    expect(normalizeMenuSelection(['roles', '../secret']).ok).toBe(false)
    expect(normalizeMenuSelection(['roles', 'portal'])).toEqual({
      ok: true,
      menuKeys: ['roles', 'portal'],
    })
  })

  it('路径停在已批准的资源上', () => {
    expect(paths.tenantDisable('a/b')).toBe('/platform/tenants/a%2Fb/disable')
    expect(paths.roleMenus('r1')).toBe('/roles/r1/menus')
    const serialized = JSON.stringify(paths)
    expect(serialized).not.toContain('password-capability')
    expect(serialized).not.toContain('/platform/accounts')
    expect(serialized).not.toContain('cancel-disable')
    expect(serialized).not.toContain('object-permissions')
  })
})
