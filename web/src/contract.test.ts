import { readdirSync, readFileSync, statSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')

function filesIn(directory: string): string[] {
  const entries = readdirSync(directory)
  const files: string[] = []
  for (const entry of entries) {
    const path = join(directory, entry)
    if (statSync(path).isDirectory()) files.push(...filesIn(path))
    else if (path.endsWith('.ts') || path.endsWith('.vue')) files.push(path)
  }
  return files
}

describe('不把未批准项写进客户端契约', () => {
  it('源码不调用未批准路径，也不引用占位错误码', () => {
    const forbidden = [
      'password-capability-switches',
      '/platform/accounts',
      'cancel-disable',
      'switchTenant',
      'object-permissions',
      'entryId',
      'pageNum',
      'totalPages',
      'ActionResult',
      'TENANT_ENTER_UNDECIDED',
      'PASSWORD_CHANGE_UNDECIDED',
      'currentPassword',
    ]
    const sources = filesIn(join(root, 'src'))
      .filter((path) => !path.endsWith('.test.ts'))
      .map((path) => readFileSync(path, 'utf8'))
    for (const word of forbidden) {
      expect(sources.some((source) => source.includes(word)), word).toBe(false)
    }
  })

  it('登录页没有租户选择、忘记密码或注册', () => {
    const source = readFileSync(join(root, 'src/views/LoginView.vue'), 'utf8')
    expect(source).not.toContain('tenantId')
    expect(source).not.toContain('忘记密码')
    expect(source).not.toContain('注册')
    expect(source).toContain('账号')
    expect(source).toContain('口令')
  })
})
