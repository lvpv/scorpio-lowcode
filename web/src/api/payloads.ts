export const DATA_SCOPES = ['self', 'org', 'org_and_descendants', 'all'] as const

export type DataScope = (typeof DATA_SCOPES)[number]

/**
 * 本页为了对照已有管理入口列出的短键。
 * 不是已批准的产品键名，也不能当成任意地址配置。
 */
export const IMPLEMENTATION_MENU_KEYS = [
  { key: 'tenants', label: '租户' },
  { key: 'org-units', label: '组织' },
  { key: 'persons', label: '人员' },
  { key: 'roles', label: '角色' },
  { key: 'dicts', label: '字典' },
  { key: 'audit-logs', label: '审计' },
  { key: 'file-rules', label: '文件允许规则' },
  { key: 'portal', label: '门户' },
] as const

export function loginPayload(username: string, password: string) {
  return { username, password }
}

export function changePasswordPayload(newPassword: string) {
  return { newPassword }
}

export function tenantPayload(name: string) {
  return { name }
}

export function grantPayload(platformAccountId: string) {
  return { platformAccountId }
}

export function menuPayload(menuKeys: string[]) {
  return { menuKeys }
}

export function dataScopePayload(scope: DataScope) {
  return { scope }
}

export function isDataScope(value: string): value is DataScope {
  return (DATA_SCOPES as readonly string[]).includes(value)
}

/** 拒绝地址或路径形态，避免菜单变成任意 URL 配置。 */
export function isPathOrUrlShaped(key: string): boolean {
  const value = key.trim()
  if (!value) return true
  if (/\s/.test(value)) return true
  if (value.includes('://')) return true
  if (value.startsWith('/') || value.startsWith('./') || value.startsWith('../')) return true
  if (value.includes('\\') || value.includes('?') || value.includes('#') || value.includes('&')) {
    return true
  }
  if (value.includes('/')) return true
  return false
}

export function normalizeMenuSelection(
  checked: string[],
): { ok: true; menuKeys: string[] } | { ok: false; message: string } {
  const menuKeys = [...new Set(checked.map((key) => key.trim()).filter(Boolean))]
  if (menuKeys.some(isPathOrUrlShaped)) {
    return { ok: false, message: '菜单键不能是地址或路径。还没有保存。' }
  }
  return { ok: true, menuKeys }
}
