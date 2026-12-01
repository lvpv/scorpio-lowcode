import type { Actions } from '@/api/parsers'

/** 客户端分页大小，不是已批准的产品规则。 */
export const CLIENT_PAGE_SIZE = 20

export const ACTION_ROWS: { key: keyof Actions; label: string }[] = [
  { key: 'view', label: '查看' },
  { key: 'create', label: '新增' },
  { key: 'update', label: '修改' },
  { key: 'delete', label: '删除' },
  { key: 'import', label: '导入' },
  { key: 'export', label: '导出' },
]

export function subjectLabel(subjectType: string): string {
  if (subjectType === 'platform_account') return '平台管理者'
  if (subjectType === 'person') return '人员'
  return subjectType || '未知主体'
}

export function tenantStatusLabel(status: string): string {
  if (status === 'active') return '使用中（active）'
  if (status === 'disabled') return '已停用（disabled）'
  return status ? `状态 ${status}` : '状态未知'
}

export function formatTimestamp(value: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date)
}

export function actionText(actions: Actions, key: keyof Actions): string {
  const row = ACTION_ROWS.find((item) => item.key === key)
  const label = row?.label ?? key
  return `${label}：${actions[key] ? '可执行' : '不可执行'}`
}

export function cellText(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean') {
    return String(value)
  }
  return JSON.stringify(value)
}

export function pageFromQuery(value: unknown): number {
  const raw = typeof value === 'string' ? Number(value) : 1
  if (!Number.isInteger(raw) || raw < 1) return 1
  return raw
}
