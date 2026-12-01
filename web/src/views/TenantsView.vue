<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { createTenant, disableTenant, enterTenant, grantTenant, listTenants } from '@/api/governance'
import type { Tenant } from '@/api/parsers'
import GapNotice from '@/components/GapNotice.vue'
import PageState from '@/components/PageState.vue'
import { formatTimestamp, tenantStatusLabel } from '@/display'
import { clearDraft, readDraft, writeDraft } from '@/session/drafts'
import { refreshSession } from '@/session/store'
import { errorText, loadInto, usePageState } from './load'

const { status, problem } = usePageState()
const tenants = ref<Tenant[]>([])
const name = ref(readDraft('tenant-name'))
const grantAccountId = ref(readDraft('grant-account-id'))
const grantTenantId = ref('')
const creating = ref(false)
const granting = ref(false)
const pendingId = ref('')
const success = ref('')
const actionError = ref('')
const disableTarget = ref<Tenant | null>(null)

const grantChoices = computed(() => tenants.value)

function rememberName(value: string | number) {
  name.value = String(value)
  writeDraft('tenant-name', name.value)
}

function rememberGrantAccount(value: string | number) {
  grantAccountId.value = String(value)
  writeDraft('grant-account-id', grantAccountId.value)
}

async function load() {
  const rows = await loadInto(status, problem, listTenants, (items) => items.length === 0)
  if (rows) {
    tenants.value = rows
    if (!grantTenantId.value && rows[0]) grantTenantId.value = rows[0].id
  }
}

async function submitCreate() {
  actionError.value = ''
  success.value = ''
  if (!name.value.trim()) {
    actionError.value = '请填写租户名称。还没有提交。'
    return
  }
  creating.value = true
  try {
    const created = await createTenant(name.value.trim())
    const createdId =
      created && typeof created === 'object' && typeof (created as { id?: unknown }).id === 'string'
        ? (created as { id: string }).id
        : null
    name.value = ''
    clearDraft('tenant-name')
    await load()
    if (!createdId) {
      success.value = '已创建。你同时获得了这个租户的管理授权。没有自动建立组织。请在列表里进入该租户。'
      return
    }
    try {
      await enterTenant(createdId)
      await refreshSession()
      success.value = '已创建并进入该租户。你同时获得了这个租户的管理授权。没有自动建立组织。'
    } catch (error) {
      actionError.value = `租户已创建。进入时没有成功。${errorText(error)}`
    }
  } catch (error) {
    actionError.value = errorText(error)
  } finally {
    creating.value = false
  }
}

async function enter(tenant: Tenant) {
  pendingId.value = tenant.id
  actionError.value = ''
  success.value = ''
  try {
    await enterTenant(tenant.id)
    await refreshSession()
    success.value = `已进入「${tenant.name}」。`
  } catch (error) {
    actionError.value = errorText(error)
  } finally {
    pendingId.value = ''
  }
}

function askDisable(tenant: Tenant) {
  disableTarget.value = tenant
}

async function confirmDisable() {
  const tenant = disableTarget.value
  if (!tenant) return
  pendingId.value = tenant.id
  actionError.value = ''
  success.value = ''
  try {
    await disableTenant(tenant.id)
    disableTarget.value = null
    success.value = `已停用「${tenant.name}」。第一版不能在这里重新启用，也没有删除数据。`
    await load()
    await refreshSession()
  } catch (error) {
    actionError.value = errorText(error)
  } finally {
    pendingId.value = ''
  }
}

async function submitGrant() {
  actionError.value = ''
  success.value = ''
  if (!grantTenantId.value || !grantAccountId.value.trim()) {
    actionError.value = '请选择租户并填写平台管理者账号 id。还没有提交。'
    return
  }
  granting.value = true
  try {
    await grantTenant(grantTenantId.value, grantAccountId.value.trim())
    grantAccountId.value = ''
    clearDraft('grant-account-id')
    success.value = '已授予该租户的管理授权。这不会创建平台管理者。'
  } catch (error) {
    actionError.value = errorText(error)
  } finally {
    granting.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <article>
    <h1>租户</h1>
    <GapNotice title="添加平台管理者、重新启用和删除">
      <p>添加下一位平台管理者还没有已批准的路径，这里不能创建账号，也不会列出账号。</p>
      <p>第一版不能重新启用，也不能删除租户。停用之后谁还可以进入，还没有核定，这里不替它做决定。</p>
    </GapNotice>
    <p v-if="success" role="status">{{ success }}</p>
    <p v-if="actionError" role="alert">{{ actionError }}</p>

    <form v-if="status !== 'forbidden'" novalidate @submit.prevent="submitCreate">
      <h2>创建租户</h2>
      <div class="field">
        <label for="tenant-name">名称</label>
        <a-input
          :model-value="name"
          :input-attrs="{ id: 'tenant-name', name: 'name', required: true }"
          @update:model-value="rememberName"
        />
      </div>
      <a-button html-type="submit" type="primary" :loading="creating" :disabled="creating">创建</a-button>
    </form>

    <PageState
      :status="status"
      :description="status === 'empty' ? '还没有租户。冷启动不会自动创建租户。' : problem"
      @retry="load"
    />

    <div v-if="status === 'ready'" class="table-wrap">
      <table>
        <caption>已授权的租户</caption>
        <thead>
          <tr>
            <th scope="col">名称</th>
            <th scope="col">状态</th>
            <th scope="col">创建时间</th>
            <th scope="col">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="tenant in tenants" :key="tenant.id">
            <th scope="row">{{ tenant.name }}</th>
            <td>{{ tenantStatusLabel(tenant.status) }}</td>
            <td>{{ formatTimestamp(tenant.createdAt) }}</td>
            <td class="inline-actions">
              <a-button
                type="primary"
                :loading="pendingId === tenant.id"
                :disabled="pendingId === tenant.id"
                @click="enter(tenant)"
              >
                进入
              </a-button>
              <a-button
                v-if="tenant.status === 'active'"
                status="danger"
                :disabled="pendingId === tenant.id"
                @click="askDisable(tenant)"
              >
                停用
              </a-button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <form v-if="status === 'ready'" novalidate @submit.prevent="submitGrant">
      <h2>授予租户管理授权</h2>
      <p>填写已经存在的平台管理者 id。添加账号和授予授权是两件事。</p>
      <div class="field">
        <label for="grant-tenant">租户</label>
        <select id="grant-tenant" v-model="grantTenantId" name="tenantId">
          <option v-for="tenant in grantChoices" :key="tenant.id" :value="tenant.id">
            {{ tenant.name }}（{{ tenantStatusLabel(tenant.status) }}）
          </option>
        </select>
      </div>
      <div class="field">
        <label for="grant-account">平台管理者账号 id</label>
        <a-input
          :model-value="grantAccountId"
          :input-attrs="{ id: 'grant-account', name: 'platformAccountId', autocomplete: 'off' }"
          @update:model-value="rememberGrantAccount"
        />
      </div>
      <a-button html-type="submit" type="primary" :loading="granting" :disabled="granting">授予</a-button>
    </form>

    <a-modal
      :visible="disableTarget !== null"
      title="停用租户"
      :footer="false"
      @cancel="disableTarget = null"
    >
      <p v-if="disableTarget">
        停用后，第一版不能在这里重新启用，也不会删除「{{ disableTarget.name }}」或它的数据。停用之后谁还可以进入，还没有核定。
      </p>
      <div class="button-row">
        <a-button @click="disableTarget = null">返回</a-button>
        <a-button status="danger" type="primary" @click="confirmDisable">停用</a-button>
      </div>
    </a-modal>
  </article>
</template>
