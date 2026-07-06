/** API 基础配置 */
const BASE_URL = 'http://localhost:8080/api'

/** 通用响应结构 */
interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

/** 获取 token */
function getToken(): string {
  return uni.getStorageSync('token') || ''
}

/** 封装 uni.request 为 Promise */
function request<T = any>(options: {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  data?: any
  header?: Record<string, string>
}): Promise<T> {
  return new Promise((resolve, reject) => {
    const token = getToken()
    const header: Record<string, string> = {
      'Content-Type': 'application/json',
      ...options.header,
    }
    if (token) {
      header['Authorization'] = `Bearer ${token}`
    }

    uni.request({
      url: BASE_URL + options.url,
      method: options.method || 'GET',
      data: options.data,
      header,
      success: (res) => {
        const statusCode = res.statusCode
        const body = res.data as ApiResponse<T>

        if (statusCode === 200 || statusCode === 201) {
          resolve(body.data)
          return
        }

        if (statusCode === 401) {
          // Don't intercept for login/register endpoints — let the caller handle it
          if (options.url.includes('/auth/login') || options.url.includes('/auth/register')) {
            const msg = body?.message || '用户名或密码错误'
            uni.showToast({ title: msg, icon: 'none' })
            reject(new Error(msg))
            return
          }
          // Token expired, clear and redirect to login
          uni.removeStorageSync('token')
          uni.removeStorageSync('user')
          uni.showToast({ title: '登录已过期，请重新登录', icon: 'none' })
          setTimeout(() => {
            uni.navigateTo({ url: '/pages/login/index' })
          }, 1500)
          reject(new Error('unauthorized'))
          return
        }

        const msg = body?.message || `请求失败 (${statusCode})`
        uni.showToast({ title: msg, icon: 'none' })
        reject(new Error(msg))
      },
      fail: (err) => {
        uni.showToast({ title: '网络错误', icon: 'none' })
        reject(new Error(err.errMsg || 'network error'))
      },
    })
  })
}

/** 便捷方法 */
export const http = {
  get: <T = any>(url: string, data?: any) => request<T>({ url, method: 'GET', data }),
  post: <T = any>(url: string, data?: any) => request<T>({ url, method: 'POST', data }),
  put: <T = any>(url: string, data?: any) => request<T>({ url, method: 'PUT', data }),
  del: <T = any>(url: string, data?: any) => request<T>({ url, method: 'DELETE', data }),
}

/** 构建代理 URL（用于视频/图片直链） */
export function buildProxyUrl(folderId: number, path: string, download = false): string {
  const token = getToken()
  let url = `${BASE_URL.replace('/api', '')}/api/files/proxy?folder_id=${folderId}&path=${encodeURIComponent(path)}`
  if (download) {
    url += '&download=1'
  }
  url += `&_t=${token}`
  return url
}

export default http
