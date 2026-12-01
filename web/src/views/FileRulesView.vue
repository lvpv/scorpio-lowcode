<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getFileRules } from '@/api/governance'
import type { FileRules } from '@/api/parsers'
import PageState from '@/components/PageState.vue'
import { loadInto, usePageState } from './load'

const { status, problem } = usePageState()
const rules = ref<FileRules | null>(null)

async function load() {
  rules.value = (await loadInto(status, problem, getFileRules)) ?? null
}

onMounted(() => {
  void load()
})
</script>

<template>
  <article>
    <h1>文件允许规则</h1>
    <p>只能查看，不能修改。</p>
    <PageState :status="status" :description="problem" @retry="load" />
    <section v-if="rules && status === 'ready'">
      <h2>可见规则</h2>
      <pre class="rule-text">{{ rules.visibleRuleText }}</pre>
      <h2>结构化只读值</h2>
      <ul>
        <li v-for="extension in rules.allowedExtensions" :key="extension">{{ extension }}</li>
      </ul>
      <p>maxSizeBytes：{{ rules.maxSizeBytes }}</p>
    </section>
  </article>
</template>
