<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { logout } from '@/api/governance'
import AppearanceSwitch from '@/components/AppearanceSwitch.vue'
import { subjectLabel } from '@/display'
import { clearSession, session } from '@/session/store'
import { errorText } from './load'

const router = useRouter()
const loggingOut = ref(false)
const logoutError = ref('')

const current = computed(() => session.value)
const entered = computed(
  () =>
    current.value?.subjectType === 'platform_account' &&
    typeof current.value.currentTenantId === 'string' &&
    current.value.currentTenantId.length > 0,
)

async function signOut() {
  loggingOut.value = true
  logoutError.value = ''
  try {
    await logout()
    clearSession()
    await router.replace('/login')
  } catch (error) {
    logoutError.value = errorText(error)
  } finally {
    loggingOut.value = false
  }
}
</script>

<template>
  <div class="app-shell">
    <aside class="shell-side">
      <p class="product-name">scorpio-lowcode</p>
      <p v-if="current">
        {{ current.displayName || current.subjectId }}
        <span>{{ subjectLabel(current.subjectType) }}</span>
      </p>
      <AppearanceSwitch />
      <a-button type="outline" :loading="loggingOut" :disabled="loggingOut" @click="signOut">
        退出
      </a-button>
      <p v-if="logoutError" role="alert">{{ logoutError }}</p>
      <nav class="app-nav" aria-label="工作区">
        <router-link to="/">首页</router-link>
        <router-link v-if="current?.subjectType === 'platform_account'" to="/tenants">租户</router-link>
        <template v-if="entered">
          <router-link to="/org-units">组织</router-link>
          <router-link to="/persons">人员</router-link>
          <router-link to="/roles">角色</router-link>
          <router-link to="/dicts">字典</router-link>
        </template>
        <router-link to="/audit-logs">审计</router-link>
        <router-link to="/file-rules">文件允许规则</router-link>
      </nav>
    </aside>
    <main id="main" class="shell-main" tabindex="-1">
      <router-view />
    </main>
  </div>
</template>
