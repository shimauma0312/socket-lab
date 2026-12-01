import { AlreadyRunningError } from '../domain/LogGenerator'

/** 仮ログ生成のユースケースと画面をつなぐ */
export const useLogGenerator = () => {
  const { $logGenerationService } = useNuxtApp()
  const error = ref('')

  const run = async (action: () => Promise<void>) => {
    error.value = ''
    try {
      await action()
    } catch (e) {
      console.error(e)
      error.value = e instanceof AlreadyRunningError ? e.message : '操作に失敗しました'
    }
  }

  const start = () => run(() => $logGenerationService.start(100, 500))
  const stop = () => run(() => $logGenerationService.stop())

  return { error: readonly(error), start, stop }
}
