<script setup lang="ts">
import type { LogEntry } from '../domain/LogEntry'
import type { LogStreamStatus } from './useLogStream'
import { useLogStream } from './useLogStream'

const { entries, status, connect, disconnect } = useLogStream()

const STATUS_LABELS: Record<LogStreamStatus, string> = {
  disconnected: '未接続',
  connecting: '接続中…',
  connected: '受信中',
  lost: '接続が切れました。切断中のログは表示されません',
}

const isActive = computed(() => status.value === 'connecting' || status.value === 'connected')

const isError = (entry: LogEntry) => entry.level === 'error' || entry.level === 'fatal'

const formatTime = (date: Date) => date.toLocaleString('ja-JP')

// 最下部を見ているときだけ、新しいログに追従する
const list = ref<HTMLElement | null>(null)
watch(entries, async () => {
  const el = list.value
  if (!el) return
  const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 40
  await nextTick()
  if (atBottom) el.scrollTop = el.scrollHeight
})
</script>

<template>
  <div>
    <div>
      <button v-if="isActive" class="secondary" @click="disconnect">Disconnect</button>
      <button v-else @click="connect">Connect</button>
      {{ STATUS_LABELS[status] }}
    </div>

    <div ref="list" class="log-list">
      <div v-for="entry in entries" :key="entry.id" :class="{ error: isError(entry) }">
        {{ formatTime(entry.occurredAt) }} [{{ entry.level }}] {{ entry.app }}: {{ entry.message }}
        {{ entry.context ? JSON.stringify(entry.context) : '' }}
      </div>
    </div>
  </div>
</template>

<style scoped>
button {
  width: auto;
}

.log-list {
  height: 70vh;
  overflow-y: auto;
  overflow-wrap: anywhere;
}

.error {
  color: red;
}
</style>
