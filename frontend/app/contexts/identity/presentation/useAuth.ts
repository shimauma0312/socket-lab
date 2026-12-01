import type { User } from '../domain/User'

/** 認証ユースケースと、画面の状態・遷移をつなぐ */
export const useAuth = () => {
  const { $authService } = useNuxtApp()
  const user = useState<User | null>('user', () => null)
  const router = useRouter()

  const login = async (username: string, password: string) => {
    try {
      user.value = await $authService.login({ username, password })
      await router.push('/')
    } catch (e) {
      console.error(e)
      alert('Login failed')
    }
  }

  const logout = async () => {
    try {
      await $authService.logout()
      user.value = null
      await router.push('/login')
    } catch (e) {
      console.error(e)
    }
  }

  const fetchUser = async () => {
    try {
      user.value = await $authService.currentUser()
    } catch (e) {
      console.error('ユーザー取得失敗', e)
      user.value = null
    }
  }

  return { user: readonly(user), login, logout, fetchUser }
}
