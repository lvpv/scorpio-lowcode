<script setup lang="ts">
defineProps<{
  title: string
}>()
</script>

<template>
  <aside class="gap-notice" role="note">
    <p class="gap-title">未接通：{{ title }}</p>
    <div class="gap-body">
      <slot />
    </div>
  </aside>
</template>
