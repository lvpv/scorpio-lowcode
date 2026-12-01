import { ref, type Ref } from 'vue'
import { ApiError } from '@/api/http'

export type PageStatus = 'loading' | 'ready' | 'empty' | 'error' | 'forbidden'

export function isForbidden(error: unknown): boolean {
  return error instanceof ApiError && (error.status === 403 || error.code === 'PERMISSION_DENIED')
}

export function errorText(error: unknown, fallback = '操作没有成功。'): string {
  if (error instanceof ApiError && error.message.trim()) return error.message
  if (error instanceof Error && error.message.trim()) return error.message
  return fallback
}

export function usePageState() {
  const status = ref<PageStatus>('loading')
  const problem = ref('')
  return { status, problem }
}

export async function loadInto<T>(
  status: Ref<PageStatus>,
  problem: Ref<string>,
  task: () => Promise<T>,
  empty?: (value: T) => boolean,
): Promise<T | undefined> {
  status.value = 'loading'
  problem.value = ''
  try {
    const value = await task()
    status.value = empty?.(value) ? 'empty' : 'ready'
    return value
  } catch (error) {
    problem.value = errorText(error)
    status.value = isForbidden(error) ? 'forbidden' : 'error'
    return undefined
  }
}
