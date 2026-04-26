export const useAuth = () => {
  const config = useRuntimeConfig()
  const router = useRouter()
  
  const user = useState<{
    id: number
    username: string
    email: string
    role: string
  } | null>('auth-user', () => null)
  
  const isLoggedIn = computed(() => !!user.value)
  
  const initAuth = () => {
    if (import.meta.client) {
      const storedUser = localStorage.getItem('user')
      if (storedUser) {
        try {
          user.value = JSON.parse(storedUser)
        } catch {
          localStorage.removeItem('user')
        }
      }
    }
  }
  
  const setUser = (userData: typeof user.value, accessToken: string, refreshToken?: string) => {
    user.value = userData
    if (import.meta.client) {
      localStorage.setItem('user', JSON.stringify(userData))
      localStorage.setItem('access_token', accessToken)
      if (refreshToken) {
        localStorage.setItem('refresh_token', refreshToken)
      }
    }
  }
  
  const logout = () => {
    user.value = null
    if (import.meta.client) {
      localStorage.removeItem('user')
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
    }
    router.push('/')
  }
  
  const getToken = () => {
    if (import.meta.client) {
      return localStorage.getItem('access_token')
    }
    return null
  }
  
  const loginWithPassword = async (username: string, password: string) => {
    const response = await $fetch<{
      code: number
      message: string
      data?: {
        access_token: string
        refresh_token: string
        user: typeof user.value
      }
    }>(`${config.public.apiBase}/auth/login`, {
      method: 'POST',
      body: { username, password }
    })
    
    if (response.code === 200 && response.data) {
      setUser(response.data.user, response.data.access_token, response.data.refresh_token)
      return { success: true }
    }
    
    return { success: false, message: response.message }
  }
  
  const loginWithGoogle = () => {
    if (import.meta.client) {
      window.location.href = '/api/auth/google'
    }
  }
  
  const loginWithTelegram = () => {
    if (import.meta.client) {
      window.location.href = '/api/auth/telegram'
    }
  }
  
  const handleOAuthCallback = async (provider: 'google' | 'telegram') => {
    const urlParams = new URLSearchParams(window.location.search)
    const code = urlParams.get('code')
    const state = urlParams.get('state')
    
    if (!code) {
      return { success: false, message: '授权码无效' }
    }
    
    try {
      const response = await $fetch<{
        code: number
        message: string
        data?: {
          access_token: string
          refresh_token: string
          user: typeof user.value
        }
      }>(`${config.public.apiBase}/auth/${provider}/callback`, {
        method: 'POST',
        body: { code, state }
      })
      
      if (response.code === 200 && response.data) {
        setUser(response.data.user, response.data.access_token, response.data.refresh_token)
        return { success: true }
      }
      
      return { success: false, message: response.message }
    } catch (error: any) {
      return { success: false, message: error.data?.message || '登录失败' }
    }
  }
  
  const register = async (username: string, email: string, password: string) => {
    const response = await $fetch<{
      code: number
      message: string
    }>(`${config.public.apiBase}/auth/register`, {
      method: 'POST',
      body: { username, email, password }
    })
    
    if (response.code === 200) {
      return { success: true }
    }
    
    return { success: false, message: response.message }
  }
  
  return {
    user,
    isLoggedIn,
    initAuth,
    setUser,
    logout,
    getToken,
    loginWithPassword,
    loginWithGoogle,
    loginWithTelegram,
    handleOAuthCallback,
    register
  }
}