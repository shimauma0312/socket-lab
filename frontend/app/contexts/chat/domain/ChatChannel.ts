import type { ChatMessage, MessageBody } from './ChatMessage'

export interface ChatChannelListener {
  onConnected: () => void
  onMessage: (message: ChatMessage) => void
  onDisconnected: () => void
}

/** チャットの通信路へのポート。実装はinfrastructure層に置く */
export interface ChatChannel {
  open(listener: ChatChannelListener): void
  send(body: MessageBody): void
  close(): void
}
