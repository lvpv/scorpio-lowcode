<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listAuditLogs } from '@/api/governance'
import { auditColumnKeys } from '@/api/parsers'
import PageState from '@/components/PageState.vue'
import { cellText, CLIENT_PAGE_SIZE, pageFromQuery } from '@/display'
import { loadInto, usePageState } from './load'

const route = useRoute()
const router = useRouter()
const { status, problem } = usePageState()
const items = ref<Record<string, unknown>[]>([])
const columns = ref<string[]>([])
const page = ref(1)
const pageSize = ref(CLIENT_PAGE_SIZE)
const total = ref(0)

async function load() {
  const requested = pageFromQuery(route.query.page)
  const result = await loadInto(
    status,
    problem,
    () => listAuditLogs(requested, CLIENT_PAGE_SIZE),
    (value) => value.total === 0,
  )
  if (!result) return
  items.value = result.items
  columns.value = auditColumnKeys(result.items)
  page.value = result.page
  pageSize.value = result.pageSize
  total.value = result.total
}

function changePage(next: number) {
  void router.replace({ query: { page: String(next) } })
}

onMounted(() => {
  void load()
})

watch(
  () => route.query.page,
  () => {
    void load()
  },
)
</script>

<template>
  <article>
    <h1>审计</h1>
    <p>按返回的字段显示时间、操作者、操作类型和对象信息。这里不能导出。</p>
    <PageState
      :status="status"
      :description="status === 'empty' ? '还没有审计记录。' : problem"
      @retry="load"
    />
    <div v-if="status === 'ready'" class="table-wrap">
      <table>
        <caption>审计记录</caption>
        <thead>
          <tr>
            <th v-for="column in columns" :key="column" scope="col">{{ column }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, index) in items" :key="index">
            <td v-for="column in columns" :key="column">{{ cellText(item[column]) }}</td>
          </tr>
        </tbody>
      </table>
      <p v-if="items.length === 0">这一页没有记录。</p>
      <a-pagination
        :current="page"
        :page-size="pageSize"
        :total="total"
        :show-total="true"
        :show-page-size="false"
        @change="changePage"
      />
    </div>
  </article>
</template>
