import type { Session } from '@/api/parsers'

export type RedirectDecision = {
  type: 'redirect'
  path: string
  query?: Record<string, string>
}

export type GuardDecision = { type: 'allow' } | RedirectDecision

export function safeInternalPath(value: string): string | null {
  if (!value.startsWith('/')) return null
  if (value.startsWith('//') || value.startsWith('/\\')) return null
  if (value.includes('\\')) return null
  if (value.includes('://')) return null
  return value
}

export function pathnameOf(path: string): string {
  return path.split('?')[0]?.split('#')[0] ?? path
}

export function guardDecision(path: string, current: Session | null): GuardDecision {
  const pathname = pathnameOf(path)
  if (!current) {
    if (pathname === '/login') return { type: 'allow' }
    return loginRedirect(path)
  }
  if (current.mustChangePassword) {
    if (pathname === '/change-password') return { type: 'allow' }
    return { type: 'redirect', path: '/change-password' }
  }
  if (pathname === '/login' || pathname === '/change-password') {
    return { type: 'redirect', path: '/' }
  }
  return { type: 'allow' }
}

export function loginRedirect(fullPath: string): RedirectDecision {
  const safe = safeInternalPath(fullPath)
  if (!safe || pathnameOf(safe) === '/login') return { type: 'redirect', path: '/login' }
  return { type: 'redirect', path: '/login', query: { redirect: safe } }
}
