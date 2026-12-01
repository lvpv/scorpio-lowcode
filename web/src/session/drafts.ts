const PREFIX = 'scorpio-lowcode.draft.'

export function readDraft(key: string): string {
  try {
    return localStorage.getItem(PREFIX + key) ?? ''
  } catch {
    return ''
  }
}

export function writeDraft(key: string, value: string) {
  try {
    if (!value) localStorage.removeItem(PREFIX + key)
    else localStorage.setItem(PREFIX + key, value)
  } catch {
    /* 草稿只是尽量保留，失败时不阻断提交。 */
  }
}

export function clearDraft(key: string) {
  try {
    localStorage.removeItem(PREFIX + key)
  } catch {
    /* 同上。 */
  }
}
