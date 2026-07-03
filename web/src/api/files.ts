import request from './request'

export const filesApi = {
  listFiles(folderId: number, path?: string, page?: number, pageSize?: number) {
    return request.get('/files/list', {
      params: { folder_id: folderId, path, page, page_size: pageSize },
    }) as Promise<any>
  },

  getFileInfo(folderId: number, path: string) {
    return request.get('/files/info', {
      params: { folder_id: folderId, path },
    }) as Promise<any>
  },

  getDownloadUrl(folderId: number, path: string) {
    return request.get('/files/download', {
      params: { folder_id: folderId, path },
    }) as Promise<any>
  },

  getPreviewUrl(folderId: number, path: string) {
    return request.get('/files/preview', {
      params: { folder_id: folderId, path },
    }) as Promise<any>
  },

  /** Build a proxy URL that streams the file through the Gateway (supports video/audio preview) */
  getProxyUrl(folderId: number, path: string, download = false) {
    const token = localStorage.getItem('token') || ''
    const base = `/api/files/proxy?folder_id=${folderId}&path=${encodeURIComponent(path)}`
    const sep = '&'
    return `${base}${download ? sep + 'download=1' : ''}&_t=${token}`
  },
}

export const accessApi = {
  unlock(code: string) {
    return request.post('/access/unlock', { code }) as Promise<any>
  },
}

export const userApi = {
  updateProfile(data: { email?: string }) {
    return request.put('/user/profile', data) as Promise<any>
  },

  changePassword(data: { old_password: string; new_password: string }) {
    return request.put('/user/password', data) as Promise<any>
  },

  getMyLogs(params?: { page?: number; page_size?: number }) {
    return request.get('/user/logs', { params }) as Promise<any>
  },

  getMyAccessCodes() {
    return request.get('/user/access-codes') as Promise<any>
  },
}

export const appearanceApi = {
  get() {
    return request.get('/appearance') as Promise<any>
  },
}
