import { safeInternalPath } from './guard'

const FAILURE_KEY = 'scorpio-lowcode.auth-failure'
const INTERRUPT_KEY = 'scorpio-lowcode.password-interrupted'

export type AuthFailureNotice = {
  text: string
  returnTo: string
}

export function rememberAuthFailure(returnTo: string) {
  const safe = safeInternalPath(returnTo)
  if (!safe) return
  try {
    sessionStorage.setItem(
      FAILURE_KEY,
      JSON.stringify({ text: '刚才的操作没有成功。', returnTo: safe } satisfies AuthFailureNotice),
    )
  } catch {
    /* 无法保留提示时，登录页仍会要求重新登录。 */
  }
}

export function consumeAuthFailure(): AuthFailureNotice | null {
  try {
    const raw = sessionStorage.getItem(FAILURE_KEY)
    sessionStorage.removeItem(FAILURE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<AuthFailureNotice>
    if (parsed.text !== '刚才的操作没有成功。' || typeof parsed.returnTo !== 'string') return null
    const returnTo = safeInternalPath(parsed.returnTo)
    if (!returnTo) return null
    return { text: parsed.text, returnTo }
  } catch {
    return null
  }
}

export function markPasswordInterrupted() {
  try {
    sessionStorage.setItem(INTERRUPT_KEY, '1')
  } catch {
    /* 提示丢失时，改口令页仍会拦住后续配置。 */
  }
}

export function consumePasswordInterrupted(): boolean {
  try {
    const value = sessionStorage.getItem(INTERRUPT_KEY)
    sessionStorage.removeItem(INTERRUPT_KEY)
    return value === '1'
  } catch {
    return false
  }
}
