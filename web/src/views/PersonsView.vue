<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listPersons } from '@/api/governance'
import type { Person } from '@/api/parsers'
import GapNotice from '@/components/GapNotice.vue'
import PageState from '@/components/PageState.vue'
import { CLIENT_PAGE_SIZE, pageFromQuery } from '@/display'
import { loadInto, usePageState } from './load'

const route = useRoute()
const router = useRouter()
const { status, problem } = usePageState()
const people = ref<Person[]>([])
const page = ref(1)
const pageSize = ref(CLIENT_PAGE_SIZE)
const total = ref(0)

async function load() {
  const requested = pageFromQuery(route.query.page)
  const result = await loadInto(
    status,
    problem,
    () => listPersons(requested, CLIENT_PAGE_SIZE),
    (value) => value.total === 0,
  )
  if (!result) return
  people.value = result.items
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
    <h1>人员</h1>
    <GapNotice title="新增、停用、取消停用、分配角色和调整组织">
      <p>这些动作已确认要支持，但还没有已批准的请求路径。取消停用不是启用租户。这里只显示已写出的读取，不返回口令。</p>
    </GapNotice>
    <PageState
      :status="status"
      :description="status === 'empty' ? '这个租户里还没有人员。' : problem"
      @retry="load"
    />
    <div v-if="status === 'ready'" class="table-wrap">
      <table>
        <caption>当前租户的人员</caption>
        <thead>
          <tr>
            <th scope="col">账号</th>
            <th scope="col">显示名</th>
            <th scope="col">组织</th>
            <th scope="col">状态</th>
            <th scope="col">角色</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="person in people" :key="person.id">
            <th scope="row">
              <router-link :to="`/persons/${person.id}`">{{ person.username }}</router-link>
            </th>
            <td>{{ person.displayName }}</td>
            <td>
              <router-link v-if="person.orgUnitId" :to="`/org-units/${person.orgUnitId}`">
                {{ person.orgUnitId }}
              </router-link>
              <span v-else>—</span>
            </td>
            <td>{{ person.status }}</td>
            <td>{{ person.roleIds.length ? person.roleIds.join('、') : '—' }}</td>
          </tr>
        </tbody>
      </table>
      <p v-if="people.length === 0">这一页没有记录。</p>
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
