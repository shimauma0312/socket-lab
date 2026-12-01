/** 配信されたチャットメッセージ */
export interface ChatMessage {
  readonly body: string
  readonly senderId: number
  readonly senderName: string
  readonly sentAt: Date
}

export const isSentBy = (message: ChatMessage, participantId: number): boolean =>
  message.senderId === participantId

export class EmptyMessageError extends Error {
  constructor() {
    super('空のメッセージは送信できません')
    this.name = 'EmptyMessageError'
  }
}

/** 送信できる本文(値オブジェクト)。必ず create を通して作る */
export class MessageBody {
  private constructor(readonly value: string) {}

  static create(text: string): MessageBody {
    if (text.trim() === '') throw new EmptyMessageError()
    return new MessageBody(text)
  }
}
