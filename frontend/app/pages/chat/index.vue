<script setup lang="ts">
import ChatRoom from '~/contexts/chat/presentation/ChatRoom.vue'
import { useAuth } from '~/contexts/identity/presentation/useAuth'

definePageMeta({
  middleware: 'auth'
})

const { user } = useAuth()
</script>

<template>
  <ChatRoom :participant-id="user?.id ?? null" />
</template>
