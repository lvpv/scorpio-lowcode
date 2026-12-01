import { ref } from 'vue'
import { ApiError } from '@/api/http'
import { getSession } from '@/api/governance'
import type { Session } from '@/api/parsers'

export const session = ref<Session | null>(null)
export const sessionReady = ref(false)

export async function refreshSession(): Promise<Session | null> {
  try {
    const next = await getSession()
    session.value = next
    return next
  } catch (error) {
    if (
      error instanceof ApiError &&
      (error.status === 401 || error.code === 'SESSION_EXPIRED' || error.code === 'UNAUTHENTICATED')
    ) {
      session.value = null
      return null
    }
    throw error
  } finally {
    sessionReady.value = true
  }
}

export function clearSession() {
  session.value = null
  sessionReady.value = true
}
