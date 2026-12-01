import type { ChatMessage } from '../domain/ChatMessage'
import { EmptyMessageError } from '../domain/ChatMessage'

/** チャットのユースケースと画面の状態をつなぐ。画面を離れたら切断する */
export const useChat = () => {
  const { $createChatService } = useNuxtApp()
  const service = $createChatService()

  const messages = ref<ChatMessage[]>([])
  const isConnected = ref(false)

  onMounted(() => {
    service.join({
      onConnected: () => { isConnected.value = true },
      onMessage: (message) => { messages.value.push(message) },
      onDisconnected: () => { isConnected.value = false },
    })
  })

  onBeforeUnmount(() => service.leave())

  /** 送信できたら true */
  const post = (text: string): boolean => {
    try {
      service.post(text)
      return true
    } catch (e) {
      if (!(e instanceof EmptyMessageError)) console.warn(e)
      return false
    }
  }

  return { messages, isConnected, post }
}
