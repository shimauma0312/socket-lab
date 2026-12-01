import type { WebSocketConnection } from '../../shared/infrastructure/WebSocketConnection'
import type { LogStream, LogStreamListener } from '../domain/LogStream'
import { toLogEntry } from './logEntryMapper'

export class WebSocketLogStream implements LogStream {
  constructor(private readonly connection: WebSocketConnection) {}

  open(listener: LogStreamListener): void {
    this.connection.open({
      onOpen: listener.onConnected,
      onMessage: (data) => {
        const entry = toLogEntry(data)
        if (entry) listener.onEntry(entry)
        else console.warn('ログとして解釈できないデータを無視しました', data)
      },
      onClose: listener.onDisconnected,
    })
  }

  close(): void {
    this.connection.close()
  }
}
