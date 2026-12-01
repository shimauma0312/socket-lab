export interface WebSocketHandlers {
  onOpen: () => void
  onMessage: (data: unknown) => void
  onClose: () => void
}

/** どのコンテキストからも使える、JSONベースのWebSocket接続。業務の意味は知らない */
export class WebSocketConnection {
  private socket: WebSocket | null = null

  constructor(private readonly url: string) {}

  open(handlers: WebSocketHandlers): void {
    this.close()

    const socket = new WebSocket(this.url)
    this.socket = socket

    // 閉じた後や張り直した後に、古い接続のイベントを流さない
    const isCurrent = () => this.socket === socket

    socket.onopen = () => {
      if (isCurrent()) handlers.onOpen()
    }
    socket.onmessage = (event) => {
      if (!isCurrent()) return
      let data: unknown
      try {
        data = JSON.parse(event.data)
      } catch (e) {
        console.error('受信データがJSONではありません', e)
        return
      }
      handlers.onMessage(data)
    }
    socket.onclose = () => {
      if (!isCurrent()) return
      this.socket = null
      handlers.onClose()
    }
    socket.onerror = (event) => {
      if (isCurrent()) console.error('WebSocketエラー', event)
    }
  }

  send(data: unknown): void {
    if (this.socket?.readyState !== WebSocket.OPEN) {
      throw new Error('WebSocketが接続されていません')
    }
    this.socket.send(JSON.stringify(data))
  }

  close(): void {
    const socket = this.socket
    this.socket = null
    socket?.close()
  }
}
