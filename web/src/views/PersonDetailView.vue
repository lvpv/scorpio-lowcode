<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { getPerson } from '@/api/governance'
import type { Person } from '@/api/parsers'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const route = useRoute()
const { status, problem } = usePageState()
const person = ref<Person | null>(null)

async function load() {
  const id = String(route.params.personId ?? '')
  person.value = (await loadInto(status, problem, () => getPerson(id))) ?? null
}

onMounted(() => {
  void load()
})

watch(
  () => route.params.personId,
  () => {
    void load()
  },
)
</script>

<template>
  <article>
    <p><router-link to="/persons">返回人员</router-link></p>
    <h1>人员</h1>
    <PageState :status="status" :description="problem" @retry="load" />
    <dl v-if="person && status === 'ready'">
      <div>
        <dt>账号</dt>
        <dd>{{ person.username }}</dd>
      </div>
      <div>
        <dt>显示名</dt>
        <dd>{{ person.displayName }}</dd>
      </div>
      <div>
        <dt>组织</dt>
        <dd>
          <router-link v-if="person.orgUnitId" :to="`/org-units/${person.orgUnitId}`">
            {{ person.orgUnitId }}
          </router-link>
          <span v-else>—</span>
        </dd>
      </div>
      <div>
        <dt>状态</dt>
        <dd>{{ person.status }}</dd>
      </div>
      <div>
        <dt>角色</dt>
        <dd>
          <ul v-if="person.roleIds.length">
            <li v-for="roleId in person.roleIds" :key="roleId">
              <router-link :to="`/roles/${roleId}`">{{ roleId }}</router-link>
            </li>
          </ul>
          <span v-else>—</span>
        </dd>
      </div>
    </dl>
  </article>
</template>
