<script setup lang="ts">
import { useLogGenerator } from './useLogGenerator'

const { error, start, stop } = useLogGenerator()
</script>

<template>
  <div>
    <button @click="start">仮ログ生成を開始</button>
    <button class="secondary" @click="stop">停止</button>
    {{ error }}
  </div>
</template>

<style scoped>
button {
  width: auto;
  margin-right: 8px;
}
</style>
