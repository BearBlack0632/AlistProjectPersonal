import http, { buildProxyUrl } from './request'

export interface AlistFile {
  name: string
  size: number
  is_dir: boolean
  modified: string
  sign: string
  thumb: string
  type: number
}

export interface AlistFileList {
  content: AlistFile[]
  total: number
  readme: string
  write: boolean
  provider: string
}

export const filesApi = {
  /** 列出文件夹内容 */
  listFiles(folderId: number, path?: string, page?: number, pageSize?: number) {
    return http.get<AlistFileList>('/files/list', {
      folder_id: folderId,
      path: path || '/',
      page: page || 1,
      page_size: pageSize || 50,
    })
  },

  /** 获取文件详情 */
  getFileInfo(folderId: number, path: string) {
    return http.get<AlistFile>('/files/info', { folder_id: folderId, path })
  },

  /** 获取下载链接 */
  getDownloadUrl(folderId: number, path: string) {
    return http.get<{ url: string }>('/files/download', { folder_id: folderId, path })
  },

  /** 获取预览链接 */
  getPreviewUrl(folderId: number, path: string) {
    return http.get<{ url: string }>('/files/preview', { folder_id: folderId, path })
  },

  /** 构建代理 URL（用于视频/图片直链） */
  getProxyUrl: buildProxyUrl,
}

export const accessApi = {
  /** 使用访问码解锁文件夹 */
  unlock(code: string) {
    return http.post('/access/unlock', { code })
  },
}

export const userApi = {
  /** 修改个人资料 */
  updateProfile(data: { email?: string }) {
    return http.put('/user/profile', data)
  },

  /** 修改密码 */
  changePassword(data: { old_password: string; new_password: string }) {
    return http.put('/user/password', data)
  },

  /** 我的访问日志 */
  getMyLogs(params?: { page?: number; page_size?: number }) {
    return http.get('/user/logs', { params })
  },

  /** 我的访问码 */
  getMyAccessCodes() {
    return http.get('/user/access-codes')
  },
}
