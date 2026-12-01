import type { LogGenerator } from '../domain/LogGenerator'

/** 仮ログ生成のユースケース */
export class LogGenerationService {
  constructor(private readonly generator: LogGenerator) {}

  start(count: number, intervalMs: number): Promise<void> {
    return this.generator.start({ count, intervalMs })
  }

  stop(): Promise<void> {
    return this.generator.stop()
  }
}
