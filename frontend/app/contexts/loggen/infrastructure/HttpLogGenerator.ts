import type { GenerationPlan } from '../domain/GenerationPlan'
import { AlreadyRunningError } from '../domain/LogGenerator'
import type { LogGenerator } from '../domain/LogGenerator'

const isConflict = (e: unknown) =>
  e instanceof Error && 'statusCode' in e && e.statusCode === 409

export class HttpLogGenerator implements LogGenerator {
  constructor(private readonly baseURL: string) {}

  async start(plan: GenerationPlan): Promise<void> {
    try {
      await this.post('start', { count: plan.count, interval_ms: plan.intervalMs })
    } catch (e) {
      throw isConflict(e) ? new AlreadyRunningError() : e
    }
  }

  async stop(): Promise<void> {
    await this.post('stop', {})
  }

  private post(action: string, body: Record<string, number>) {
    return $fetch(`/api/loggen/${action}`, {
      method: 'POST',
      body,
      baseURL: this.baseURL,
      credentials: 'include',
    })
  }
}
