export const useAuth = () => {
  const user = useState<any>('user', () => null)
  const router = useRouter()

  const login = async (username: string, password: string) => {
    try {
      await $fetch('http://localhost:18080/api/login', {
        method: 'POST',
        body: { username, password },
        credentials: 'include', // クッキーを含める
      })

      await fetchUser()
      router.push('/')
    } catch (e) {
      console.error(e)
      alert('Login failed')
    }
  }

  const logout = async () => {
    try {
      await $fetch('http://localhost:18080/api/logout', {
        method: 'POST',
        credentials: 'include',
      })
      user.value = null
      router.push('/login')
    } catch (e) {
      console.error(e)
    }
  }

  const fetchUser = async () => {
    try {
      const data = await $fetch('http://localhost:18080/api/me', {
        credentials: 'include',
      })

      if (data) {
        user.value = data
      } else {
        user.value = null
      }
    } catch (e) {
      user.value = null
    }
  }

  return {
    user,
    login,
    logout,
    fetchUser,
  }
}
