import { ChatService } from '~/contexts/chat/application/ChatService'
import { WebSocketChatChannel } from '~/contexts/chat/infrastructure/WebSocketChatChannel'
import { AuthService } from '~/contexts/identity/application/AuthService'
import { HttpAuthGateway } from '~/contexts/identity/infrastructure/HttpAuthGateway'
import { LogGenerationService } from '~/contexts/loggen/application/LogGenerationService'
import { HttpLogGenerator } from '~/contexts/loggen/infrastructure/HttpLogGenerator'
import { LogStreamService } from '~/contexts/logging/application/LogStreamService'
import { WebSocketLogStream } from '~/contexts/logging/infrastructure/WebSocketLogStream'
import { WebSocketConnection } from '~/contexts/shared/infrastructure/WebSocketConnection'

/** Composition Root: ポートと実装を結びつける唯一の場所 */
export default defineNuxtPlugin(() => {
  const config = useRuntimeConfig()
  const publicBase = config.public.apiBase

  // SSR時はコンテナ間のURLを使い、ブラウザのCookieを転送する
  const authGateway = import.meta.server
    ? new HttpAuthGateway(config.apiBaseInternal || publicBase, useRequestHeaders(['cookie']))
    : new HttpAuthGateway(publicBase)

  const wsBase = publicBase.replace(/^http/, 'ws')

  return {
    provide: {
      authService: new AuthService(authGateway),
      createChatService: () =>
        new ChatService(new WebSocketChatChannel(new WebSocketConnection(`${wsBase}/ws/chat`))),
      // 画面の操作からだけ使うので、ブラウザ用のURLでよい
      logGenerationService: new LogGenerationService(new HttpLogGenerator(publicBase)),
      createLogStreamService: () =>
        new LogStreamService(new WebSocketLogStream(new WebSocketConnection(`${wsBase}/ws/logs`))),
    },
  }
})
