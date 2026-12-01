import type { ChatMessage } from '../domain/ChatMessage'

/** バックエンド(backend/chat)が配信するJSONの形 */
interface ChatMessageDto {
  type: 'message'
  content: string
  sender: string
  sender_id: string
  created_at: number // UNIX秒
}

const isChatMessageDto = (data: unknown): data is ChatMessageDto => {
  if (typeof data !== 'object' || data === null) return false
  const dto = data as Record<string, unknown>
  return dto.type === 'message'
    && typeof dto.content === 'string'
    && typeof dto.sender === 'string'
    && typeof dto.sender_id === 'string'
    && typeof dto.created_at === 'number'
}

/** 外部の形式をドメインモデルに変換する。解釈できなければ null */
export const toChatMessage = (data: unknown): ChatMessage | null => {
  if (!isChatMessageDto(data)) return null
  return {
    body: data.content,
    senderId: Number(data.sender_id),
    senderName: data.sender,
    sentAt: new Date(data.created_at * 1000),
  }
}
