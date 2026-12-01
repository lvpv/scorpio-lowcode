<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { changePassword, logout } from '@/api/governance'
import AppearanceSwitch from '@/components/AppearanceSwitch.vue'
import { consumePasswordInterrupted } from '@/session/failure'
import { safeInternalPath } from '@/session/guard'
import { clearSession, refreshSession } from '@/session/store'
import { errorText } from './load'

const route = useRoute()
const router = useRouter()
const newPassword = ref('')
const confirmPassword = ref('')
const newMasked = ref(true)
const confirmMasked = ref(true)
const submitting = ref(false)
const loggingOut = ref(false)
const interrupted = ref(consumePasswordInterrupted())
const message = ref('')
const isError = ref(false)

async function submit() {
  message.value = ''
  isError.value = false
  if (!newPassword.value) {
    message.value = '请填写新口令。还没有提交。'
    isError.value = true
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    message.value = '两次填写的新口令不一致。还没有提交。'
    isError.value = true
    return
  }
  submitting.value = true
  try {
    await changePassword(newPassword.value)
    newPassword.value = ''
    confirmPassword.value = ''
    const current = await refreshSession()
    if (!current || current.mustChangePassword) {
      message.value = '还不能进入后续配置。'
      isError.value = true
      return
    }
    const requested = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.replace(safeInternalPath(requested) ?? '/')
  } catch (error) {
    message.value = errorText(error)
    isError.value = true
  } finally {
    submitting.value = false
  }
}

async function signOut() {
  loggingOut.value = true
  message.value = ''
  try {
    await logout()
    clearSession()
    await router.replace('/login')
  } catch (error) {
    message.value = errorText(error)
    isError.value = true
  } finally {
    loggingOut.value = false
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
      <h1>设置新口令</h1>
      <p>需要先设置新口令，才能进入后续配置。这次只提交新口令。</p>
      <p v-if="interrupted" role="alert">刚才的操作没有继续。</p>
      <form novalidate @submit.prevent="submit">
        <div class="field">
          <label for="new-password">新口令</label>
          <a-input-password
            v-model="newPassword"
            v-model:visibility="newMasked"
            :invisible-button="false"
            :input-attrs="{
              id: 'new-password',
              name: 'newPassword',
              autocomplete: 'new-password',
              required: true,
            }"
          >
            <template #suffix>
              <button type="button" class="text-button" @click="newMasked = !newMasked">
                {{ newMasked ? '显示口令' : '隐藏口令' }}
              </button>
            </template>
          </a-input-password>
        </div>
        <div class="field">
          <label for="confirm-password">再输入一次新口令</label>
          <a-input-password
            v-model="confirmPassword"
            v-model:visibility="confirmMasked"
            :invisible-button="false"
            :input-attrs="{
              id: 'confirm-password',
              name: 'confirmPassword',
              autocomplete: 'new-password',
              required: true,
            }"
          >
            <template #suffix>
              <button type="button" class="text-button" @click="confirmMasked = !confirmMasked">
                {{ confirmMasked ? '显示口令' : '隐藏口令' }}
              </button>
            </template>
          </a-input-password>
        </div>
        <p v-if="message" :role="isError ? 'alert' : 'status'">{{ message }}</p>
        <div class="button-row">
          <a-button html-type="submit" type="primary" :loading="submitting" :disabled="submitting">
            保存新口令
          </a-button>
          <a-button type="outline" :loading="loggingOut" :disabled="loggingOut" @click="signOut">
            退出
          </a-button>
        </div>
      </form>
    </section>
  </main>
</template>
