import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi, type UserInfo } from '@/api/auth'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(uni.getStorageSync('token') || '')
  const user = ref<UserInfo | null>(
    uni.getStorageSync('user') ? JSON.parse(uni.getStorageSync('user')) : null
  )

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const username = computed(() => user.value?.username || '')

  /** 设置登录信息 */
  function setLogin(data: { token: string; user: UserInfo }) {
    token.value = data.token
    user.value = data.user
    uni.setStorageSync('token', data.token)
    uni.setStorageSync('user', JSON.stringify(data.user))
  }

  /** 清除登录状态 */
  function clearAuth() {
    token.value = ''
    user.value = null
    uni.removeStorageSync('token')
    uni.removeStorageSync('user')
  }

  /** 用户名密码登录 */
  async function login(username: string, password: string) {
    const result = await authApi.login(username, password)
    setLogin(result)
    return result
  }

  /** 微信登录 */
  async function wxLogin() {
    return new Promise((resolve, reject) => {
      uni.login({
        provider: 'weixin',
        timeout: 5000,
        success: async (loginRes) => {
          try {
            const result = await authApi.wxLogin(loginRes.code)
            setLogin(result)
            resolve(result)
          } catch (err) {
            reject(err)
          }
        },
        fail: (err) => {
          const msg = err.errMsg || ''
          if (msg.includes('timeout') || msg.includes('fail')) {
            reject(new Error('微信登录不可用，请使用账号密码登录'))
          } else {
            reject(new Error('微信登录失败，请重试'))
          }
        },
      })
    })
  }

  /** 刷新用户信息 */
  async function refreshUser() {
    try {
      const u = await authApi.me()
      user.value = u
      uni.setStorageSync('user', JSON.stringify(u))
    } catch {
      // ignore
    }
  }

  /** 登出 */
  async function logout() {
    try {
      await authApi.logout()
    } catch {
      // ignore
    }
    clearAuth()
  }

  return {
    token,
    user,
    isLoggedIn,
    isAdmin,
    username,
    login,
    wxLogin,
    logout,
    refreshUser,
    clearAuth,
  }
})
