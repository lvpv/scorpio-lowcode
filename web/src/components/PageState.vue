<script setup lang="ts">
import type { PageStatus } from '@/views/load'

defineProps<{
  status: PageStatus
  description?: string
}>()

const emit = defineEmits<{
  retry: []
}>()
</script>

<template>
  <div v-if="status === 'loading'" class="page-state" aria-busy="true">
    <a-spin :loading="true" tip="正在加载">
      <p>正在加载</p>
    </a-spin>
  </div>
  <div v-else-if="status === 'empty'" class="page-state">
    <a-empty :description="description || '这里还没有内容'" />
  </div>
  <div v-else-if="status === 'error'" class="page-state">
    <a-result status="error" title="没有完成" :subtitle="description || '操作没有成功。'">
      <template #extra>
        <a-button type="primary" @click="emit('retry')">重试</a-button>
      </template>
    </a-result>
  </div>
  <div v-else-if="status === 'forbidden'" class="page-state">
    <a-result status="403" title="没有权限" :subtitle="description || '不能查看这一项。'" />
  </div>
</template>
