export const LOG_LEVELS = ['debug', 'info', 'warn', 'error', 'fatal'] as const

export type LogLevel = typeof LOG_LEVELS[number]

export const isLogLevel = (value: unknown): value is LogLevel =>
  LOG_LEVELS.some(level => level === value)

/** アプリから送られてきた1件のログ */
export interface LogEntry {
  readonly id: number
  readonly app: string
  readonly level: LogLevel
  readonly message: string
  readonly context: Readonly<Record<string, unknown>> | null
  readonly occurredAt: Date
}
