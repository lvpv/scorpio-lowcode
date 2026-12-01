import { ApiError } from './http'
import { isDataScope, type DataScope } from './payloads'

export type WorkEntries = {
  manager: boolean
  builder: boolean
  user: boolean
}

export type Session = {
  subjectType: string
  subjectId: string
  displayName: string
  mustChangePassword: boolean
  tenantId: string | null
  currentTenantId: string | null
  tenantStatus: 'active' | 'disabled' | null
  workEntries: WorkEntries
}

export type LoginResult = {
  subjectType: string
  subjectId: string
  mustChangePassword: boolean
  tenantId: string | null
  currentTenantId: string | null
}

export type Page<T> = {
  items: T[]
  page: number
  pageSize: number
  total: number
}

export type Tenant = {
  id: string
  name: string
  status: string
  createdAt: string
}

export type OrgUnit = {
  id: string
  parentId: string | null
  name: string
}

export type OrgNode = OrgUnit & { children: OrgNode[] }

export type FlatOrg = OrgUnit & { depth: number }

export type Person = {
  id: string
  username: string
  displayName: string
  orgUnitId: string | null
  status: string
  roleIds: string[]
}

export type Role = {
  id: string
  name: string
}

export type Dict = {
  id: string
  name: string
  status: string
}

export type DictItem = {
  id: string
  valueKey: string
  label: string
  status: string
  sort: number
}

export type FileRules = {
  allowedExtensions: string[]
  maxSizeBytes: number
  visibleRuleText: string
}

export type Actions = {
  view: boolean
  create: boolean
  update: boolean
  delete: boolean
  import: boolean
  export: boolean
}

export type PortalEntry = {
  appId: string
  pageId: string | null
  title: string
  actions: Actions
}

export type Portal = {
  workEntries: WorkEntries
  entries: PortalEntry[]
}

function shape(message: string): never {
  throw new ApiError(200, 'RESPONSE_SHAPE', message, [])
}

function recordOf(value: unknown, message: string): Record<string, unknown> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) shape(message)
  return value as Record<string, unknown>
}

function requiredString(record: Record<string, unknown>, key: string, message: string): string {
  const value = record[key]
  if (typeof value !== 'string') shape(message)
  return value
}

function nullableString(value: unknown, message: string): string | null {
  if (value === null) return null
  if (typeof value === 'string') return value
  shape(message)
}

export function parseItemList(payload: unknown): unknown[] {
  if (Array.isArray(payload)) return payload
  if (payload && typeof payload === 'object' && Array.isArray((payload as { items?: unknown }).items)) {
    return (payload as { items: unknown[] }).items
  }
  shape('列表响应不是数组，也没有 items。')
}

export function parsePage<T>(payload: unknown, mapItem: (item: unknown) => T): Page<T> {
  const record = recordOf(payload, '分页响应缺少 items、page、pageSize、total。')
  if (
    !Array.isArray(record.items) ||
    typeof record.page !== 'number' ||
    typeof record.pageSize !== 'number' ||
    typeof record.total !== 'number'
  ) {
    shape('分页响应缺少 items、page、pageSize、total。')
  }
  return {
    items: record.items.map(mapItem),
    page: record.page,
    pageSize: record.pageSize,
    total: record.total,
  }
}

function parseWorkEntries(value: unknown, message: string): WorkEntries {
  const record = recordOf(value, message)
  const read = (key: keyof WorkEntries) => {
    if (typeof record[key] !== 'boolean') shape(message)
    return record[key] as boolean
  }
  return { manager: read('manager'), builder: read('builder'), user: read('user') }
}

export function parseSession(payload: unknown): Session {
  const record = recordOf(payload, '会话响应不完整。')
  if (typeof record.mustChangePassword !== 'boolean') shape('会话响应不完整。')
  const tenantStatus = record.tenantStatus
  if (tenantStatus !== 'active' && tenantStatus !== 'disabled' && tenantStatus !== null) {
    shape('会话响应里的 tenantStatus 无法识别。')
  }
  return {
    subjectType: requiredString(record, 'subjectType', '会话响应不完整。'),
    subjectId: requiredString(record, 'subjectId', '会话响应不完整。'),
    displayName: requiredString(record, 'displayName', '会话响应不完整。'),
    mustChangePassword: record.mustChangePassword,
    tenantId: nullableString(record.tenantId, '会话响应不完整。'),
    currentTenantId: nullableString(record.currentTenantId, '会话响应不完整。'),
    tenantStatus,
    workEntries: parseWorkEntries(record.workEntries, '会话响应不完整。'),
  }
}

export function parseLogin(payload: unknown): LoginResult {
  const record = recordOf(payload, '登录响应不完整。')
  if (typeof record.mustChangePassword !== 'boolean') shape('登录响应不完整。')
  return {
    subjectType: requiredString(record, 'subjectType', '登录响应不完整。'),
    subjectId: requiredString(record, 'subjectId', '登录响应不完整。'),
    mustChangePassword: record.mustChangePassword,
    tenantId: nullableString(record.tenantId, '登录响应不完整。'),
    currentTenantId: nullableString(record.currentTenantId, '登录响应不完整。'),
  }
}

export function parseTenant(payload: unknown): Tenant {
  const record = recordOf(payload, '租户响应缺少 id 或 name。')
  return {
    id: requiredString(record, 'id', '租户响应缺少 id 或 name。'),
    name: requiredString(record, 'name', '租户响应缺少 id 或 name。'),
    status: requiredString(record, 'status', '租户响应缺少 status。'),
    createdAt: requiredString(record, 'createdAt', '租户响应缺少 createdAt。'),
  }
}

export function parseTenants(payload: unknown): Tenant[] {
  return parseItemList(payload).map(parseTenant)
}

export function parseOrgUnit(payload: unknown): OrgUnit {
  const record = recordOf(payload, '组织响应缺少 id、parentId 或 name。')
  return {
    id: requiredString(record, 'id', '组织响应缺少 id、parentId 或 name。'),
    parentId: nullableString(record.parentId, '组织响应缺少 id、parentId 或 name。'),
    name: requiredString(record, 'name', '组织响应缺少 id、parentId 或 name。'),
  }
}

export function parseOrgUnits(payload: unknown): OrgUnit[] {
  return parseItemList(payload).map(parseOrgUnit)
}

export function buildOrgTree(items: OrgUnit[]): OrgNode[] {
  const nodes = new Map<string, OrgNode>()
  for (const item of items) {
    nodes.set(item.id, { ...item, children: [] })
  }
  const roots: OrgNode[] = []
  for (const node of nodes.values()) {
    const parent = node.parentId ? nodes.get(node.parentId) : undefined
    if (parent && parent.id !== node.id) parent.children.push(node)
    else roots.push(node)
  }
  return roots
}

export function flattenOrg(nodes: OrgNode[], depth = 0): FlatOrg[] {
  const rows: FlatOrg[] = []
  for (const node of nodes) {
    rows.push({ id: node.id, parentId: node.parentId, name: node.name, depth })
    rows.push(...flattenOrg(node.children, depth + 1))
  }
  return rows
}

export function parsePerson(payload: unknown): Person {
  const record = recordOf(payload, '人员响应不完整。')
  if (!Array.isArray(record.roleIds) || record.roleIds.some((id) => typeof id !== 'string')) {
    shape('人员响应不完整。')
  }
  return {
    id: requiredString(record, 'id', '人员响应不完整。'),
    username: requiredString(record, 'username', '人员响应不完整。'),
    displayName: requiredString(record, 'displayName', '人员响应不完整。'),
    orgUnitId: nullableString(record.orgUnitId, '人员响应不完整。'),
    status: requiredString(record, 'status', '人员响应不完整。'),
    roleIds: record.roleIds as string[],
  }
}

export function parsePersonsPage(payload: unknown): Page<Person> {
  return parsePage(payload, parsePerson)
}

export function parseRole(payload: unknown): Role {
  const record = recordOf(payload, '角色响应缺少 id 或 name。')
  return {
    id: requiredString(record, 'id', '角色响应缺少 id 或 name。'),
    name: requiredString(record, 'name', '角色响应缺少 id 或 name。'),
  }
}

export function parseRoles(payload: unknown): Role[] {
  return parseItemList(payload).map(parseRole)
}

export function parseMenuKeys(payload: unknown): string[] {
  const record = recordOf(payload, '菜单响应缺少 menuKeys。')
  if (!Array.isArray(record.menuKeys) || record.menuKeys.some((key) => typeof key !== 'string')) {
    shape('菜单响应缺少 menuKeys。')
  }
  return record.menuKeys as string[]
}

export function parseDataScope(payload: unknown): DataScope | null {
  const record = recordOf(payload, '数据范围响应缺少 scope。')
  if (!('scope' in record)) shape('数据范围响应缺少 scope。')
  if (record.scope === null) return null
  if (typeof record.scope === 'string' && isDataScope(record.scope)) return record.scope
  shape('数据范围不是已写出的四档或 null。')
}

export function parseDict(payload: unknown): Dict {
  const record = recordOf(payload, '字典响应不完整。')
  return {
    id: requiredString(record, 'id', '字典响应不完整。'),
    name: requiredString(record, 'name', '字典响应不完整。'),
    status: requiredString(record, 'status', '字典响应不完整。'),
  }
}

export function parseDicts(payload: unknown): Dict[] {
  return parseItemList(payload).map(parseDict)
}

export function parseDictItem(payload: unknown): DictItem {
  const record = recordOf(payload, '字典项响应不完整。')
  if (typeof record.sort !== 'number') shape('字典项响应不完整。')
  return {
    id: requiredString(record, 'id', '字典项响应不完整。'),
    valueKey: requiredString(record, 'valueKey', '字典项响应不完整。'),
    label: requiredString(record, 'label', '字典项响应不完整。'),
    status: requiredString(record, 'status', '字典项响应不完整。'),
    sort: record.sort,
  }
}

export function parseDictItems(payload: unknown): DictItem[] {
  return parseItemList(payload).map(parseDictItem)
}

export function parseFileRules(payload: unknown): FileRules {
  const record = recordOf(payload, '文件规则响应不完整。')
  if (
    !Array.isArray(record.allowedExtensions) ||
    record.allowedExtensions.some((item) => typeof item !== 'string') ||
    typeof record.maxSizeBytes !== 'number' ||
    typeof record.visibleRuleText !== 'string'
  ) {
    shape('文件规则响应不完整。')
  }
  return {
    allowedExtensions: record.allowedExtensions as string[],
    maxSizeBytes: record.maxSizeBytes,
    visibleRuleText: record.visibleRuleText,
  }
}

const ACTION_KEYS = ['view', 'create', 'update', 'delete', 'import', 'export'] as const

function parseActions(value: unknown): Actions {
  const record = recordOf(value, '门户入口缺少 actions。')
  const actions = {} as Actions
  for (const key of ACTION_KEYS) {
    if (typeof record[key] !== 'boolean') shape('门户入口缺少 actions。')
    actions[key] = record[key] as boolean
  }
  return actions
}

export function parsePortal(payload: unknown): Portal {
  const record = recordOf(payload, '门户响应不完整。')
  if (!Array.isArray(record.entries)) shape('门户响应不完整。')
  const entries = record.entries.map((item) => {
    const entry = recordOf(item, '门户响应不完整。')
    const pageId = entry.pageId
    if (pageId !== null && typeof pageId !== 'string') shape('门户响应不完整。')
    return {
      appId: requiredString(entry, 'appId', '门户响应不完整。'),
      pageId,
      title: requiredString(entry, 'title', '门户响应不完整。'),
      actions: parseActions(entry.actions),
    }
  })
  return {
    workEntries: parseWorkEntries(record.workEntries, '门户响应不完整。'),
    entries,
  }
}

export function parseAuditPage(payload: unknown): Page<Record<string, unknown>> {
  return parsePage(payload, (item) => {
    const record = recordOf(item, '审计记录不是对象。')
    return record
  })
}

export function auditColumnKeys(items: Record<string, unknown>[]): string[] {
  const present = new Set<string>()
  for (const item of items) {
    for (const key of Object.keys(item)) present.add(key)
  }
  const preferred = [
    'createdAt',
    'occurredAt',
    'at',
    'time',
    'actor',
    'operator',
    'operatorName',
    'username',
    'action',
    'operationType',
    'type',
    'objectType',
    'objectId',
    'object',
    'summary',
    'message',
    'tenantId',
    'id',
  ]
  const leading = preferred.filter((key) => present.has(key))
  const rest = [...present].filter((key) => !preferred.includes(key)).sort()
  return [...leading, ...rest]
}
