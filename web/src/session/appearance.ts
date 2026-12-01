import { ref } from 'vue'

export type Appearance = 'light' | 'dark'

export const APPEARANCE_KEY = 'scorpio-lowcode.appearance'

export const appearance = ref<Appearance>('light')

function readStored(): Appearance {
  try {
    return localStorage.getItem(APPEARANCE_KEY) === 'dark' ? 'dark' : 'light'
  } catch {
    return 'light'
  }
}

export function applyAppearance(value: Appearance) {
  appearance.value = value
  document.documentElement.dataset.appearance = value
  document.documentElement.style.colorScheme = value
  if (value === 'dark') document.body.setAttribute('arco-theme', 'dark')
  else document.body.removeAttribute('arco-theme')
  try {
    localStorage.setItem(APPEARANCE_KEY, value)
  } catch {
    /* 当前环境不能保存外观时，本次仍切换。 */
  }
}

export function initAppearance() {
  applyAppearance(readStored())
}

export function toggleAppearance() {
  applyAppearance(appearance.value === 'dark' ? 'light' : 'dark')
}
