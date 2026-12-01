<script setup lang="ts">
import LogGeneratorPanel from '~/contexts/loggen/presentation/LogGeneratorPanel.vue'
import LogViewer from '~/contexts/logging/presentation/LogViewer.vue'

definePageMeta({
  middleware: 'auth'
})
</script>

<template>
  <div class="logs-page">
    <LogGeneratorPanel />
    <LogViewer />
  </div>
</template>

<style scoped>
.logs-page {
  width: calc(100vw - 40px);
}
</style>
