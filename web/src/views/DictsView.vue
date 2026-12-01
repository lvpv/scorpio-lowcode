<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listDicts } from '@/api/governance'
import type { Dict } from '@/api/parsers'
import GapNotice from '@/components/GapNotice.vue'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const { status, problem } = usePageState()
const dicts = ref<Dict[]>([])

async function load() {
  const list = await loadInto(status, problem, listDicts, (items) => items.length === 0)
  if (list) dicts.value = list
}

onMounted(() => {
  void load()
})
</script>

<template>
  <article>
    <h1>字典</h1>
    <GapNotice title="新增、改名和停用">
      <p>维护字典的写入路径还没有在正式契约里写出，这里只显示已写出的读取。</p>
    </GapNotice>
    <PageState
      :status="status"
      :description="status === 'empty' ? '还没有字典。' : problem"
      @retry="load"
    />
    <ul v-if="status === 'ready'">
      <li v-for="dict in dicts" :key="dict.id">
        <router-link :to="`/dicts/${dict.id}`">{{ dict.name }}</router-link>
        <span>状态 {{ dict.status }}</span>
      </li>
    </ul>
  </article>
</template>
