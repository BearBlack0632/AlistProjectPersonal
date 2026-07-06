import http from './request'

export interface LoginResult {
  token: string
  expires_at: string
  user: UserInfo
}

export interface UserInfo {
  id: number
  username: string
  email: string
  role: 'admin' | 'user'
  status: 'active' | 'disabled'
  wx_openid?: string
  created_at: string
  updated_at: string
}

export const authApi = {
  /** 用户名密码登录 */
  login(username: string, password: string) {
    return http.post<LoginResult>('/auth/login', { username, password })
  },

  /** 注册 */
  register(username: string, password: string) {
    return http.post<UserInfo>('/auth/register', { username, password })
  },

  /** 微信登录 */
  wxLogin(code: string) {
    return http.post<LoginResult>('/auth/wx-login', { code })
  },

  /** 绑定微信到已有账号 */
  wxBindUser(code: string, username: string, password: string) {
    return http.post<LoginResult>('/auth/wx-binduser', { code, username, password })
  },

  /** 获取当前用户信息 */
  me() {
    return http.get<UserInfo>('/auth/me')
  },

  /** 登出 */
  logout() {
    return http.post('/auth/logout')
  },

  /** 刷新 token */
  refresh() {
    return http.post<LoginResult>('/auth/refresh')
  },
}
