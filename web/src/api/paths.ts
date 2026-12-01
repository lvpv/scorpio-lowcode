/** 正式 19 已写出、且本刀会调用的路径。建议路径不在这里。 */
export const paths = {
  login: '/auth/login',
  changePassword: '/auth/change-password',
  logout: '/auth/logout',
  session: '/auth/session',
  tenants: '/platform/tenants',
  tenantDisable: (tenantId: string) =>
    `/platform/tenants/${encodeURIComponent(tenantId)}/disable`,
  tenantEnter: (tenantId: string) =>
    `/platform/tenants/${encodeURIComponent(tenantId)}/enter`,
  tenantGrants: (tenantId: string) =>
    `/platform/tenants/${encodeURIComponent(tenantId)}/grants`,
  orgUnits: '/org-units',
  orgUnit: (orgUnitId: string) => `/org-units/${encodeURIComponent(orgUnitId)}`,
  persons: '/persons',
  person: (personId: string) => `/persons/${encodeURIComponent(personId)}`,
  roles: '/roles',
  role: (roleId: string) => `/roles/${encodeURIComponent(roleId)}`,
  roleMenus: (roleId: string) => `/roles/${encodeURIComponent(roleId)}/menus`,
  roleDataScope: (roleId: string) =>
    `/roles/${encodeURIComponent(roleId)}/data-scope`,
  dicts: '/dicts',
  dictItems: (dictId: string) => `/dicts/${encodeURIComponent(dictId)}/items`,
  auditLogs: '/audit-logs',
  fileRules: '/file-rules',
  portal: '/portal',
} as const
