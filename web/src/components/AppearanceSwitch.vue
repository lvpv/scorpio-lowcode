<script setup lang="ts">
import { appearance, toggleAppearance } from '@/session/appearance'
</script>

<template>
  <button type="button" class="appearance-switch" :aria-pressed="appearance === 'dark'" @click="toggleAppearance">
    {{ appearance === 'dark' ? '当前是暗色，切换到浅色' : '当前是浅色，切换到暗色' }}
  </button>
</template>
