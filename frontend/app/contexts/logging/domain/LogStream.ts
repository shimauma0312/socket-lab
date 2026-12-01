import type { LogEntry } from './LogEntry'

export interface LogStreamListener {
  onConnected: () => void
  onEntry: (entry: LogEntry) => void
  onDisconnected: () => void
}

/** ログのリアルタイム配信へのポート。接続した時点以降のログだけが届く */
export interface LogStream {
  open(listener: LogStreamListener): void
  close(): void
}
