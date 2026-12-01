<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { listOrgUnits } from '@/api/governance'
import { buildOrgTree, flattenOrg, type OrgUnit } from '@/api/parsers'
import GapNotice from '@/components/GapNotice.vue'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const { status, problem } = usePageState()
const units = ref<OrgUnit[]>([])
const rows = computed(() => flattenOrg(buildOrgTree(units.value)))

async function load() {
  const list = await loadInto(status, problem, listOrgUnits, (items) => items.length === 0)
  if (list) units.value = list
}

onMounted(() => {
  void load()
})
</script>

<template>
  <article>
    <h1>组织</h1>
    <GapNotice title="创建、改名、调整层级和删除">
      <p>这些动作已确认要支持，但还没有已批准的请求路径，所以这里只显示已写出的读取。</p>
      <p>组织是否停用仍未定，这里不提供停用或启用。创建租户不会自动建立同名根组织。</p>
    </GapNotice>
    <PageState
      :status="status"
      :description="status === 'empty' ? '这个租户里还没有组织。' : problem"
      @retry="load"
    />
    <ul v-if="status === 'ready'">
      <li v-for="row in rows" :key="row.id" class="org-row" :style="{ marginLeft: `${row.depth * 16}px` }">
        <router-link :to="`/org-units/${row.id}`">{{ row.name }}</router-link>
        <span v-if="row.parentId">上级 {{ row.parentId }}</span>
        <span v-else>没有上级</span>
      </li>
    </ul>
  </article>
</template>
