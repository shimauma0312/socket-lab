import type { WebSocketConnection } from '../../shared/infrastructure/WebSocketConnection'
import type { ChatChannel, ChatChannelListener } from '../domain/ChatChannel'
import type { MessageBody } from '../domain/ChatMessage'
import { toChatMessage } from './chatMessageMapper'

export class WebSocketChatChannel implements ChatChannel {
  constructor(private readonly connection: WebSocketConnection) {}

  open(listener: ChatChannelListener): void {
    this.connection.open({
      onOpen: listener.onConnected,
      onMessage: (data) => {
        const message = toChatMessage(data)
        if (message) listener.onMessage(message)
        else console.warn('チャットとして解釈できないデータを無視しました', data)
      },
      onClose: listener.onDisconnected,
    })
  }

  send(body: MessageBody): void {
    this.connection.send({ content: body.value })
  }

  close(): void {
    this.connection.close()
  }
}
