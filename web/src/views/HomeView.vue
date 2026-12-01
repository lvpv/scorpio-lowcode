<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getPortal } from '@/api/governance'
import PageState from '@/components/PageState.vue'
import { actionText, ACTION_ROWS, subjectLabel } from '@/display'
import type { Portal } from '@/api/parsers'
import { session } from '@/session/store'
import { errorText, usePageState } from './load'

const { status, problem } = usePageState()
const portal = ref<Portal | null>(null)
const current = computed(() => session.value)

const workEntries = computed(() => portal.value?.workEntries ?? current.value?.workEntries)

async function load() {
  status.value = 'loading'
  problem.value = ''
  try {
    portal.value = await getPortal()
    status.value = 'ready'
  } catch (error) {
    problem.value = errorText(error)
    status.value = 'error'
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <article>
    <h1>首页</h1>
    <section v-if="current">
      <h2>当前会话</h2>
      <dl>
        <div>
          <dt>显示名</dt>
          <dd>{{ current.displayName || '—' }}</dd>
        </div>
        <div>
          <dt>主体</dt>
          <dd>{{ subjectLabel(current.subjectType) }}（{{ current.subjectId }}）</dd>
        </div>
        <div>
          <dt>tenantId</dt>
          <dd>{{ current.tenantId || '—' }}</dd>
        </div>
        <div>
          <dt>
            {{
              current.subjectType === 'platform_account' ? '已进入的租户 currentTenantId' : 'currentTenantId'
            }}
          </dt>
          <dd>{{ current.currentTenantId || '—' }}</dd>
        </div>
        <div v-if="current.tenantStatus">
          <dt>tenantStatus</dt>
          <dd>{{ current.tenantStatus }}</dd>
        </div>
      </dl>
      <p v-if="current.subjectType === 'person'">
        人员登录后如何处于某一个仍可用的租户，还没有核定。这里不把 tenantId 或 currentTenantId
        当成已经选定的唯一租户。
      </p>
    </section>

    <section>
      <h2>工作入口</h2>
      <ul v-if="workEntries">
        <li>管理者：{{ workEntries.manager ? '可进入' : '当前不可进入' }}</li>
        <li>搭建者：{{ workEntries.builder ? '可进入' : '当前不可进入' }}</li>
        <li>使用人员：{{ workEntries.user ? '可进入' : '当前不可进入' }}</li>
      </ul>
      <p v-if="workEntries?.manager">
        <router-link to="/tenants">打开租户管理</router-link>
      </p>
      <PageState v-if="status !== 'ready'" :status="status" :description="problem" @retry="load" />
    </section>

    <section v-if="portal">
      <h2>门户入口</h2>
      <p v-if="portal.entries.length === 0">还没有授予的应用或页面入口。</p>
      <ul v-else>
        <li v-for="entry in portal.entries" :key="`${entry.appId}:${entry.pageId ?? ''}`">
          <p>{{ entry.title }}</p>
          <p>appId：{{ entry.appId }}</p>
          <p>{{ entry.pageId ? `pageId：${entry.pageId}` : 'pageId：无' }}</p>
          <ul>
            <li v-for="row in ACTION_ROWS" :key="row.key">{{ actionText(entry.actions, row.key) }}</li>
          </ul>
        </li>
      </ul>
      <p>打开运行时使用 appId 和 pageId。这一刀不进入运行时页面。</p>
    </section>

    <section>
      <h2>还没有已批准路径的能力</h2>
      <p>下面这些已经确认要支持，但正式契约还没有批准请求路径。这一刀不调用建议路径，也不留一个点了没有反应的入口。</p>
      <ul>
        <li>在产品内添加下一位平台管理者。</li>
        <li>忘记密码、个人中心主动修改口令、口令 90 天有效期，以及这四项的开关。</li>
        <li>组织的创建、改名、调整层级和删除。</li>
        <li>角色的创建、改名和删除。</li>
        <li>人员的新增、停用、取消停用、分配角色和调整所属组织。</li>
        <li>字典的新增、改名和停用。</li>
        <li>功能权限的勾选方式。</li>
      </ul>
      <p>组织或角色是否停用仍未定，这里不提供停用或启用。租户不能在这里重新启用，也不能删除。</p>
    </section>
  </article>
</template>
