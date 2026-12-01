<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { listDictItems } from '@/api/governance'
import type { DictItem } from '@/api/parsers'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const route = useRoute()
const { status, problem } = usePageState()
const items = ref<DictItem[]>([])

async function load() {
  const id = String(route.params.dictId ?? '')
  const list = await loadInto(status, problem, () => listDictItems(id), (value) => value.length === 0)
  if (list) items.value = list
}

onMounted(() => {
  void load()
})

watch(
  () => route.params.dictId,
  (next, previous) => {
    if (next !== previous) void load()
  },
)
</script>

<template>
  <article>
    <p><router-link to="/dicts">返回字典</router-link></p>
    <h1>字典项</h1>
    <p>只有 status 为 active 的项可以作为新选择。其他状态的项不能作为新选择，历史记录仍可以显示当时的值。</p>
    <PageState
      :status="status"
      :description="status === 'empty' ? '这个字典还没有项。' : problem"
      @retry="load"
    />
    <div v-if="status === 'ready'" class="table-wrap">
      <table>
        <caption>字典项</caption>
        <thead>
          <tr>
            <th scope="col">值</th>
            <th scope="col">显示名</th>
            <th scope="col">状态</th>
            <th scope="col">排序</th>
            <th scope="col">能否作为新选择</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <th scope="row">{{ item.valueKey }}</th>
            <td>{{ item.label }}</td>
            <td>{{ item.status }}</td>
            <td>{{ item.sort }}</td>
            <td>{{ item.status === 'active' ? '可以作为新选择' : '不能作为新选择' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </article>
</template>
