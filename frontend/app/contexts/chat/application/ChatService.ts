import type { ChatChannel, ChatChannelListener } from '../domain/ChatChannel'
import { MessageBody } from '../domain/ChatMessage'

/** チャットのユースケース */
export class ChatService {
  constructor(private readonly channel: ChatChannel) {}

  join(listener: ChatChannelListener): void {
    this.channel.open(listener)
  }

  post(text: string): void {
    this.channel.send(MessageBody.create(text))
  }

  leave(): void {
    this.channel.close()
  }
}
