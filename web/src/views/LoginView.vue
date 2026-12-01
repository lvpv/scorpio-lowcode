<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login } from '@/api/governance'
import AppearanceSwitch from '@/components/AppearanceSwitch.vue'
import { clearDraft, readDraft, writeDraft } from '@/session/drafts'
import { consumeAuthFailure } from '@/session/failure'
import { safeInternalPath } from '@/session/guard'
import { refreshSession } from '@/session/store'
import { errorText } from './load'

const route = useRoute()
const router = useRouter()
const username = ref(readDraft('login-username'))
const password = ref('')
const passwordMasked = ref(true)
const submitting = ref(false)
const priorFailure = ref(consumeAuthFailure()?.text ?? '')
const loginError = ref('')

function onUsername(value: string | number) {
  username.value = String(value)
  writeDraft('login-username', username.value)
}

async function submit() {
  loginError.value = ''
  if (!username.value.trim() || !password.value) {
    loginError.value = '请填写账号和口令。还没有提交。'
    return
  }
  submitting.value = true
  try {
    const result = await login(username.value, password.value)
    password.value = ''
    clearDraft('login-username')
    const current = await refreshSession()
    if (result.mustChangePassword || current?.mustChangePassword) {
      await router.replace('/change-password')
      return
    }
    const requested = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    const target = safeInternalPath(requested) ?? '/'
    await router.replace(target)
  } catch (error) {
    loginError.value = errorText(error, '登录没有成功。')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <main id="main" class="auth-screen">
    <section class="card">
      <div class="auth-toolbar">
        <p class="product-name">scorpio-lowcode</p>
        <AppearanceSwitch />
      </div>
      <h1>登录</h1>
      <p>使用账号和口令登录。</p>
      <p v-if="priorFailure" role="alert">{{ priorFailure }}</p>
      <form novalidate @submit.prevent="submit">
        <div class="field">
          <label for="login-username">账号</label>
          <a-input
            :model-value="username"
            :input-attrs="{
              id: 'login-username',
              name: 'username',
              autocomplete: 'username',
              required: true,
              'aria-describedby': loginError ? 'login-error' : undefined,
            }"
            @update:model-value="onUsername"
          />
        </div>
        <div class="field">
          <label for="login-password">口令</label>
          <a-input-password
            v-model="password"
            v-model:visibility="passwordMasked"
            :invisible-button="false"
            :input-attrs="{
              id: 'login-password',
              name: 'password',
              autocomplete: 'current-password',
              required: true,
              'aria-describedby': loginError ? 'login-error' : undefined,
            }"
          >
            <template #suffix>
              <button type="button" class="text-button" @click="passwordMasked = !passwordMasked">
                {{ passwordMasked ? '显示口令' : '隐藏口令' }}
              </button>
            </template>
          </a-input-password>
        </div>
        <p v-if="loginError" id="login-error" role="alert">{{ loginError }}</p>
        <a-button html-type="submit" type="primary" :loading="submitting" :disabled="submitting">
          登录
        </a-button>
      </form>
    </section>
  </main>
</template>
