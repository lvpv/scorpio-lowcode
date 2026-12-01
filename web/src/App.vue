<script setup lang="ts">
import zhCN from '@arco-design/web-vue/es/locale/lang/zh-cn'
</script>

<template>
  <a-config-provider :locale="zhCN">
    <a class="skip-link" href="#main">跳到主要内容</a>
    <router-view />
  </a-config-provider>
</template>
