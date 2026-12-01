import type { GenerationPlan } from './GenerationPlan'

export class AlreadyRunningError extends Error {
  constructor() {
    super('すでに生成中です')
    this.name = 'AlreadyRunningError'
  }
}

/** 仮ログ生成へのポート。実装はinfrastructure層に置く */
export interface LogGenerator {
  /** 生成中なら AlreadyRunningError を投げる */
  start(plan: GenerationPlan): Promise<void>
  stop(): Promise<void>
}
