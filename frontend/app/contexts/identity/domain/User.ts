/** ログイン中のユーザー。SSRのペイロードに載せるためプレーンなオブジェクトにする */
export interface User {
  readonly id: number
  readonly username: string
}
