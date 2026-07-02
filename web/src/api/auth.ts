import request from './request'
import type { User } from '@/types'

export interface LoginResult {
  token: string
  expires_at: string
  user: User
}

export const authApi = {
  login(username: string, password: string) {
    return request.post('/auth/login', { username, password }) as Promise<any>
  },

  register(username: string, password: string) {
    return request.post('/auth/register', { username, password }) as Promise<any>
  },

  logout() {
    return request.post('/auth/logout') as Promise<any>
  },

  me() {
    return request.get('/auth/me') as Promise<any>
  },

  refresh() {
    return request.post('/auth/refresh') as Promise<any>
  },
}
