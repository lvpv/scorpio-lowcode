<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listRoles } from '@/api/governance'
import type { Role } from '@/api/parsers'
import GapNotice from '@/components/GapNotice.vue'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const { status, problem } = usePageState()
const roles = ref<Role[]>([])

async function load() {
  const list = await loadInto(status, problem, listRoles, (items) => items.length === 0)
  if (list) roles.value = list
}

onMounted(() => {
  void load()
})
</script>

<template>
  <article>
    <h1>角色</h1>
    <GapNotice title="创建、改名和删除">
      <p>这些动作已确认要支持，但还没有已批准的请求路径。角色是否停用仍未定，这里不提供停用或启用。</p>
      <p>打开某个角色后，可以保存菜单授予和四档数据范围。</p>
    </GapNotice>
    <PageState
      :status="status"
      :description="status === 'empty' ? '这个租户里还没有角色。' : problem"
      @retry="load"
    />
    <ul v-if="status === 'ready'">
      <li v-for="role in roles" :key="role.id">
        <router-link :to="`/roles/${role.id}`">{{ role.name }}</router-link>
      </li>
    </ul>
  </article>
</template>
