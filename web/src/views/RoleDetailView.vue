<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { getRole, getRoleDataScope, getRoleMenus, saveRoleDataScope, saveRoleMenus } from '@/api/governance'
import type { Role } from '@/api/parsers'
import {
  DATA_SCOPES,
  IMPLEMENTATION_MENU_KEYS,
  isDataScope,
  isPathOrUrlShaped,
  normalizeMenuSelection,
  type DataScope,
} from '@/api/payloads'
import GapNotice from '@/components/GapNotice.vue'
import PageState from '@/components/PageState.vue'
import { errorText, loadInto, usePageState } from './load'

const SCOPE_LABELS: Record<DataScope, string> = {
  self: '本人',
  org: '本组织',
  org_and_descendants: '本组织及下级',
  all: '全部',
}

const route = useRoute()
const { status, problem } = usePageState()
const role = ref<Role | null>(null)
const serverKeys = ref<string[]>([])
const checked = ref<string[]>([])
const scope = ref<string>('')
const savedScope = ref<DataScope | null>(null)
const savingMenus = ref(false)
const savingScope = ref(false)
const success = ref('')
const actionError = ref('')

const knownKeys = new Set<string>(IMPLEMENTATION_MENU_KEYS.map((item) => item.key))
const extraKeys = computed(() => serverKeys.value.filter((key) => !knownKeys.has(key)))

async function load() {
  success.value = ''
  actionError.value = ''
  const id = String(route.params.roleId ?? '')
  const value = await loadInto(status, problem, async () => {
    const [nextRole, menuKeys, dataScope] = await Promise.all([
      getRole(id),
      getRoleMenus(id),
      getRoleDataScope(id),
    ])
    return { nextRole, menuKeys, dataScope }
  })
  if (!value) {
    role.value = null
    return
  }
  role.value = value.nextRole
  serverKeys.value = [...value.menuKeys]
  checked.value = [...value.menuKeys]
  savedScope.value = value.dataScope
  scope.value = value.dataScope ?? ''
}

async function saveMenus() {
  if (!role.value) return
  success.value = ''
  actionError.value = ''
  const decision = normalizeMenuSelection(checked.value)
  if (!decision.ok) {
    actionError.value = decision.message
    return
  }
  savingMenus.value = true
  try {
    await saveRoleMenus(role.value.id, decision.menuKeys)
    success.value = '已保存。刷新或下一次请求后生效。'
    serverKeys.value = decision.menuKeys
    checked.value = decision.menuKeys
  } catch (error) {
    actionError.value = errorText(error)
  } finally {
    savingMenus.value = false
  }
}

async function saveScope() {
  if (!role.value) return
  success.value = ''
  actionError.value = ''
  const selected = scope.value
  if (!isDataScope(selected)) {
    actionError.value = '请选择一档数据范围。还没有保存。'
    return
  }
  savingScope.value = true
  try {
    await saveRoleDataScope(role.value.id, selected)
    savedScope.value = selected
    success.value = '已保存。刷新或下一次请求后生效。'
  } catch (error) {
    actionError.value = errorText(error)
  } finally {
    savingScope.value = false
  }
}

onMounted(() => {
  void load()
})

watch(
  () => route.params.roleId,
  (next, previous) => {
    if (next !== previous) void load()
  },
)
</script>

<template>
  <article>
    <p><router-link to="/roles">返回角色</router-link></p>
    <h1>{{ role?.name || '角色' }}</h1>
    <GapNotice title="功能权限勾选和删除">
      <p>功能权限怎么勾选还没有已批准的路径，这里不提供矩阵。删除也还没有已批准路径。</p>
      <p>保存数据范围之后，这一刀不能把它改回未配置，因为没有已批准的清空请求。</p>
    </GapNotice>
    <PageState :status="status" :description="problem" @retry="load" />
    <p v-if="success" role="status">{{ success }}</p>
    <p v-if="actionError" role="alert">{{ actionError }}</p>

    <section v-if="role && status === 'ready'">
      <h2>菜单</h2>
      <p>下列短键只是本页对照已有入口列出的，不是已批准的产品键名。不能保存地址或路径。</p>
      <a-checkbox-group v-model="checked" direction="vertical">
        <a-checkbox v-for="item in IMPLEMENTATION_MENU_KEYS" :key="item.key" :value="item.key">
          {{ item.label }}（{{ item.key }}）
        </a-checkbox>
        <a-checkbox v-for="key in extraKeys" :key="key" :value="key">
          服务端已保存的键 {{ key }}，不在本页对照列表里。
          <span v-if="isPathOrUrlShaped(key)">这个键像地址或路径，保存前需要取消。</span>
        </a-checkbox>
      </a-checkbox-group>
      <a-button type="primary" :loading="savingMenus" :disabled="savingMenus" @click="saveMenus">
        保存菜单
      </a-button>
    </section>

    <section v-if="role && status === 'ready'">
      <h2>数据范围</h2>
      <p v-if="savedScope === null">当前：未配置。查询业务数据时看不到业务记录。</p>
      <p v-else>当前：{{ SCOPE_LABELS[savedScope] }}。</p>
      <p>未配置时看不到业务记录。多角色取并集。查看、修改、删除、导出使用同一范围。</p>
      <a-radio-group v-model="scope" direction="vertical">
        <a-radio v-for="item in DATA_SCOPES" :key="item" :value="item">{{ SCOPE_LABELS[item] }}</a-radio>
      </a-radio-group>
      <a-button type="primary" :loading="savingScope" :disabled="savingScope" @click="saveScope">
        保存数据范围
      </a-button>
    </section>
  </article>
</template>
