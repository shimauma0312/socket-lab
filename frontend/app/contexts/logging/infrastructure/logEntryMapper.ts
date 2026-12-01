import type { LogEntry } from '../domain/LogEntry'
import { isLogLevel } from '../domain/LogEntry'

const isObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value)

/** バックエンド(backend/logger/applog)が配信するJSONをドメインモデルに変換する。解釈できなければ null */
export const toLogEntry = (data: unknown): LogEntry | null => {
  if (!isObject(data)) return null

  const { id, app, level, message, context, occurred_at } = data
  if (
    typeof id !== 'number'
    || typeof app !== 'string'
    || !isLogLevel(level)
    || typeof message !== 'string'
    || typeof occurred_at !== 'string'
  ) return null

  const occurredAt = new Date(occurred_at)
  if (Number.isNaN(occurredAt.getTime())) return null

  return { id, app, level, message, context: isObject(context) ? context : null, occurredAt }
}
