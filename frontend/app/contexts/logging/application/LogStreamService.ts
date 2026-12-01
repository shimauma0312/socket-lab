import type { LogStream, LogStreamListener } from '../domain/LogStream'

/** ログ閲覧のユースケース */
export class LogStreamService {
  constructor(private readonly stream: LogStream) {}

  connect(listener: LogStreamListener): void {
    this.stream.open(listener)
  }

  disconnect(): void {
    this.stream.close()
  }
}
