import type { AuthGateway, Credentials } from '../domain/AuthGateway'
import type { User } from '../domain/User'

/** 認証のユースケース */
export class AuthService {
  constructor(private readonly gateway: AuthGateway) {}

  async login(credentials: Credentials): Promise<User> {
    await this.gateway.login(credentials)

    const user = await this.gateway.findCurrentUser()
    if (!user) {
      throw new Error('ログイン後のユーザーを取得できませんでした')
    }
    return user
  }

  logout(): Promise<void> {
    return this.gateway.logout()
  }

  currentUser(): Promise<User | null> {
    return this.gateway.findCurrentUser()
  }
}
