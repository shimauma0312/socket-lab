import type { User } from './User'

export interface Credentials {
  readonly username: string
  readonly password: string
}

/** 認証サービスへのポート。実装はinfrastructure層に置く */
export interface AuthGateway {
  /** 認証に失敗したら InvalidCredentialsError を投げる */
  login(credentials: Credentials): Promise<void>
  logout(): Promise<void>
  /** 未ログインなら null */
  findCurrentUser(): Promise<User | null>
}

export class InvalidCredentialsError extends Error {
  constructor() {
    super('ユーザー名またはパスワードが違います')
    this.name = 'InvalidCredentialsError'
  }
}
