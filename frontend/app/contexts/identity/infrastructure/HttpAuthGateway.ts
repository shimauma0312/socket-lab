import { InvalidCredentialsError } from '../domain/AuthGateway'
import type { AuthGateway, Credentials } from '../domain/AuthGateway'
import type { User } from '../domain/User'

const isUnauthorized = (e: unknown) =>
  e instanceof Error && 'statusCode' in e && e.statusCode === 401

export class HttpAuthGateway implements AuthGateway {
  /** headersにはSSR時に転送するCookieなどを渡す */
  constructor(
    private readonly baseURL: string,
    private readonly headers: Record<string, string> = {},
  ) {}

  async login(credentials: Credentials): Promise<void> {
    try {
      await this.request('/api/login', { method: 'POST', body: { ...credentials } })
    } catch (e) {
      throw isUnauthorized(e) ? new InvalidCredentialsError() : e
    }
  }

  async logout(): Promise<void> {
    await this.request('/api/logout', { method: 'POST' })
  }

  async findCurrentUser(): Promise<User | null> {
    try {
      const { id, username } = await this.request<User>('/api/me')
      return { id, username }
    } catch (e) {
      if (isUnauthorized(e)) return null
      throw e
    }
  }

  private request<T = unknown>(
    path: string,
    options: { method?: 'GET' | 'POST', body?: Record<string, unknown> } = {},
  ): Promise<T> {
    return $fetch<T>(path, {
      ...options,
      baseURL: this.baseURL,
      headers: this.headers,
      credentials: 'include',
    }) as Promise<T>
  }
}
