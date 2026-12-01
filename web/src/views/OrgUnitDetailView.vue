<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { getOrgUnit } from '@/api/governance'
import type { OrgUnit } from '@/api/parsers'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const route = useRoute()
const { status, problem } = usePageState()
const unit = ref<OrgUnit | null>(null)

async function load() {
  const id = String(route.params.orgUnitId ?? '')
  const value = await loadInto(status, problem, () => getOrgUnit(id))
  unit.value = value ?? null
}

onMounted(() => {
  void load()
})

watch(
  () => route.params.orgUnitId,
  () => {
    void load()
  },
)
</script>

<template>
  <article>
    <p><router-link to="/org-units">返回组织</router-link></p>
    <h1>组织</h1>
    <PageState :status="status" :description="problem" @retry="load" />
    <dl v-if="unit && status === 'ready'">
      <div>
        <dt>名称</dt>
        <dd>{{ unit.name }}</dd>
      </div>
      <div>
        <dt>id</dt>
        <dd>{{ unit.id }}</dd>
      </div>
      <div>
        <dt>上级</dt>
        <dd>
          <router-link v-if="unit.parentId" :to="`/org-units/${unit.parentId}`">{{ unit.parentId }}</router-link>
          <span v-else>没有上级</span>
        </dd>
      </div>
    </dl>
  </article>
</template>
