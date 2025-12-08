<script setup>
const { messages, connect, sendMessage, isConnected } = useChat()
const inputMsg = ref('')
definePageMeta({
  middleware: 'auth'
})

const { user, logout } = useAuth()

onMounted(() => {
  connect()
})

const send = () => {
    if(!inputMsg.value) return
    sendMessage(inputMsg.value, user.value.name)
    inputMsg.value = ''
}
</script>

<template>
  <div>
    <h1>チャットアプリの卵</h1>
    <p>ステータス: {{ isConnected ? '接続中' : '切断' }}</p>
    
    <ul>
      <li v-for="(msg, index) in messages" :key="index">
        {{ msg.sender }}: {{ msg.content }}
      </li>
    </ul>

    <input v-model="inputMsg" @keyup.enter="send" placeholder="なんか言うてみ？" />
    <button @click="send">送信</button>
  </div>
</template>