import type { LogEntry } from '../domain/LogEntry'

/** 画面に残す件数。超えた分は古いものから消す(サーバーには残る) */
const MAX_ENTRIES = 1000

export type LogStreamStatus = 'disconnected' | 'connecting' | 'connected' | 'lost'

/** ログ閲覧のユースケースと画面の状態をつなぐ。画面を離れたら切断する */
export const useLogStream = () => {
  const { $createLogStreamService } = useNuxtApp()
  const service = $createLogStreamService()

  const entries = shallowRef<readonly LogEntry[]>([])
  const status = ref<LogStreamStatus>('disconnected')

  /** 接続する。表示を空にして、ここから先のログだけを並べる */
  const connect = () => {
    entries.value = []
    status.value = 'connecting'
    service.connect({
      onConnected: () => { status.value = 'connected' },
      onEntry: (entry) => { entries.value = [...entries.value, entry].slice(-MAX_ENTRIES) },
      onDisconnected: () => { status.value = 'lost' },
    })
  }

  const disconnect = () => {
    service.disconnect()
    status.value = 'disconnected'
  }

  onBeforeUnmount(() => service.disconnect())

  return { entries, status: readonly(status), connect, disconnect }
}
