import { apiRequest } from './http'
import { paths } from './paths'
import {
  changePasswordPayload,
  dataScopePayload,
  grantPayload,
  loginPayload,
  menuPayload,
  tenantPayload,
  type DataScope,
} from './payloads'
import {
  parseAuditPage,
  parseDataScope,
  parseDictItems,
  parseDicts,
  parseFileRules,
  parseLogin,
  parseMenuKeys,
  parseOrgUnit,
  parseOrgUnits,
  parsePerson,
  parsePersonsPage,
  parsePortal,
  parseRole,
  parseRoles,
  parseSession,
  parseTenants,
  type Dict,
  type DictItem,
  type FileRules,
  type LoginResult,
  type OrgUnit,
  type Page,
  type Person,
  type Portal,
  type Role,
  type Session,
  type Tenant,
} from './parsers'

export function login(username: string, password: string): Promise<LoginResult> {
  return apiRequest<unknown>(paths.login, {
    method: 'POST',
    body: loginPayload(username, password),
    intent: 'action',
  }).then(parseLogin)
}

export function changePassword(newPassword: string): Promise<void> {
  return apiRequest<void>(paths.changePassword, {
    method: 'POST',
    body: changePasswordPayload(newPassword),
    intent: 'action',
  })
}

export function logout(): Promise<void> {
  return apiRequest<void>(paths.logout, { method: 'POST', intent: 'action' })
}

export function getSession(): Promise<Session> {
  return apiRequest<unknown>(paths.session, { intent: 'probe' }).then(parseSession)
}

export function listTenants(): Promise<Tenant[]> {
  return apiRequest<unknown>(paths.tenants, { intent: 'probe' }).then(parseTenants)
}

export function createTenant(name: string): Promise<unknown> {
  return apiRequest(paths.tenants, {
    method: 'POST',
    body: tenantPayload(name),
    intent: 'action',
  })
}

export function disableTenant(tenantId: string): Promise<void> {
  return apiRequest<void>(paths.tenantDisable(tenantId), { method: 'POST', intent: 'action' })
}

export function enterTenant(tenantId: string): Promise<void> {
  return apiRequest<void>(paths.tenantEnter(tenantId), { method: 'POST', intent: 'action' })
}

export function grantTenant(tenantId: string, platformAccountId: string): Promise<void> {
  return apiRequest<void>(paths.tenantGrants(tenantId), {
    method: 'POST',
    body: grantPayload(platformAccountId),
    intent: 'action',
  })
}

export function listOrgUnits(): Promise<OrgUnit[]> {
  return apiRequest<unknown>(paths.orgUnits, { intent: 'probe' }).then(parseOrgUnits)
}

export function getOrgUnit(orgUnitId: string): Promise<OrgUnit> {
  return apiRequest<unknown>(paths.orgUnit(orgUnitId), { intent: 'probe' }).then(parseOrgUnit)
}

export function listPersons(page: number, pageSize: number): Promise<Page<Person>> {
  return apiRequest<unknown>(paths.persons, {
    query: { page, pageSize },
    intent: 'probe',
  }).then(parsePersonsPage)
}

export function getPerson(personId: string): Promise<Person> {
  return apiRequest<unknown>(paths.person(personId), { intent: 'probe' }).then(parsePerson)
}

export function listRoles(): Promise<Role[]> {
  return apiRequest<unknown>(paths.roles, { intent: 'probe' }).then(parseRoles)
}

export function getRole(roleId: string): Promise<Role> {
  return apiRequest<unknown>(paths.role(roleId), { intent: 'probe' }).then(parseRole)
}

export function getRoleMenus(roleId: string): Promise<string[]> {
  return apiRequest<unknown>(paths.roleMenus(roleId), { intent: 'probe' }).then(parseMenuKeys)
}

export function saveRoleMenus(roleId: string, menuKeys: string[]): Promise<void> {
  return apiRequest<void>(paths.roleMenus(roleId), {
    method: 'PUT',
    body: menuPayload(menuKeys),
    intent: 'action',
  })
}

export function getRoleDataScope(roleId: string): Promise<DataScope | null> {
  return apiRequest<unknown>(paths.roleDataScope(roleId), { intent: 'probe' }).then(parseDataScope)
}

export function saveRoleDataScope(roleId: string, scope: DataScope): Promise<void> {
  return apiRequest<void>(paths.roleDataScope(roleId), {
    method: 'PUT',
    body: dataScopePayload(scope),
    intent: 'action',
  })
}

export function listDicts(): Promise<Dict[]> {
  return apiRequest<unknown>(paths.dicts, { intent: 'probe' }).then(parseDicts)
}

export function listDictItems(dictId: string): Promise<DictItem[]> {
  return apiRequest<unknown>(paths.dictItems(dictId), { intent: 'probe' }).then(parseDictItems)
}

export function listAuditLogs(
  page: number,
  pageSize: number,
): Promise<Page<Record<string, unknown>>> {
  return apiRequest<unknown>(paths.auditLogs, {
    query: { page, pageSize },
    intent: 'probe',
  }).then(parseAuditPage)
}

export function getFileRules(): Promise<FileRules> {
  return apiRequest<unknown>(paths.fileRules, { intent: 'probe' }).then(parseFileRules)
}

export function getPortal(): Promise<Portal> {
  return apiRequest<unknown>(paths.portal, { intent: 'probe' }).then(parsePortal)
}
