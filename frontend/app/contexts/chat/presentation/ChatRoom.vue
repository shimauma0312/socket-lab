<script setup lang="ts">
import { isSentBy } from '../domain/ChatMessage'
import { useChat } from './useChat'

// 参加者のIDだけを受け取り、identityコンテキストには依存しない
const props = defineProps<{ participantId: number | null }>()

const { messages, post } = useChat()
const inputMsg = ref('')

const isMine = (message: typeof messages.value[number]) =>
  props.participantId !== null && isSentBy(message, props.participantId)

const send = () => {
  if (post(inputMsg.value)) inputMsg.value = ''
}
</script>

<template>
  <div class="chat-container">
    <h1>チャット部屋</h1>
    <div class="messages-area">
      <div v-for="(msg, index) in messages" :key="index" class="message-row" :class="{ 'my-row': isMine(msg) }">
        <div class="bubble">
          <div class="sender-name">{{ msg.senderName }}</div>
          <div class="content">{{ msg.body }}</div>
          <div class="time">{{ msg.sentAt.toLocaleTimeString('ja-JP') }}</div>
        </div>
      </div>
    </div>

    <div class="input-area">
      <input v-model="inputMsg" @keyup.enter="send" placeholder="メッセージを入力..." />
      <button @click="send">送信</button>
    </div>
  </div>
</template>

<style scoped>
.chat-container {
  margin: 40px auto;
  padding: 0;
  background-color: #fff;
  height: 85vh;
  display: flex;
  flex-direction: column;
  border-radius: 8px;
  font-family: 'Roboto', 'Helvetica Neue', Arial, sans-serif;
  overflow: hidden;
}

h1 {
  background-color: #ef9a9a;
  color: white;
  margin: 0;
  padding: 20px;
  font-size: 1.5rem;
  font-weight: 500;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  z-index: 10;
  text-align: center;
}

.status {
  background-color: #ffebee;
  color: #e57373;
  text-align: center;
  padding: 8px;
  font-size: 0.85rem;
  font-weight: bold;
  border-bottom: 1px solid #ffcdd2;
}

.messages-area {
  flex: 1;
  overflow-y: auto;
  padding: 30px;
  background-color: #fafafa;
}

/* 1行ごと */
.message-row {
  display: flex;
  justify-content: flex-start;
  margin-bottom: 24px;
}

/* 自分 */
.message-row.my-row {
  justify-content: flex-end;
}

.bubble {
  max-width: 60%;
  padding: 16px 20px;
  border-radius: 20px;
  /* 相手の吹き出しのちょんちょん */
  border-top-left-radius: 2px;
  position: relative;
  background-color: #ffffff;
  color: #424242;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.12), 0 1px 2px rgba(0, 0, 0, 0.24);
  font-size: 1rem;
  line-height: 1.6;
}

.my-row .bubble {
  background-color: #ffcdd2;
  color: #b71c1c;
  border-radius: 20px;
  border-top-left-radius: 20px;
  /* 自分の吹き出しのちょんちょん */
  border-top-right-radius: 2px;
}

.sender-name {
  font-size: 0.8rem;
  margin-bottom: 6px;
  color: #9e9e9e;
  margin-left: 4px;
}

.my-row .sender-name {
  text-align: right;
  margin-right: 4px;
}

.time {
  font-size: 0.7rem;
  text-align: right;
  margin-top: 8px;
  opacity: 0.6;
}

.input-area {
  display: flex;
  gap: 16px;
  padding: 20px 30px;
  background-color: #fff;
  border-top: 1px solid #eee;
  align-items: center;
}

input {
  flex: 1;
  padding: 16px 24px;
  border-radius: 30px;
  border: 1px solid #e0e0e0;
  background-color: #f5f5f5;
  font-size: 1rem;
  outline: none;
  transition: all 0.3s ease;
}

input:focus {
  background-color: #fff;
  box-shadow: 0 2px 8px rgba(239, 154, 154, 0.3);
  border-color: #ef9a9a;
}

button {
  padding: 16px 32px;
  border-radius: 30px;
  border: none;
  background-color: #ef5350;
  color: white;
  font-weight: bold;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
}

button:hover {
  background-color: #e53935;
}
</style>