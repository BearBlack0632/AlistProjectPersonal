import request from './request'

// Simple in-memory request deduplication: if the same request is already
// in-flight, return the same promise instead of making a duplicate HTTP call.
const inflight = new Map<string, Promise<any>>()

function deduped<T>(key: string, fn: () => Promise<T>): Promise<T> {
  const existing = inflight.get(key)
  if (existing) return existing as Promise<T>
  const p = fn().finally(() => { inflight.delete(key) })
  inflight.set(key, p)
  return p
}

// Simple file list cache with TTL
interface CacheEntry<T> { data: T; expiresAt: number }
const listCache = new Map<string, CacheEntry<any>>()
const LIST_CACHE_TTL = 30_000 // 30s client-side cache

function cachedList<T>(key: string, fn: () => Promise<T>): Promise<T> {
  const entry = listCache.get(key)
  if (entry && Date.now() < entry.expiresAt) {
    return Promise.resolve(entry.data as T)
  }
  return deduped(key, async () => {
    const data = await fn()
    listCache.set(key, { data, expiresAt: Date.now() + LIST_CACHE_TTL })
    return data
  })
}

/** Invalidate file list cache (call after mutations) */
export function invalidateFileListCache() {
  listCache.clear()
}

export const filesApi = {
  listFiles(folderId: number, path?: string, page?: number, pageSize?: number) {
    const key = `list:${folderId}:${path}:${page}:${pageSize}`
    return cachedList(key, () =>
      request.get('/files/list', {
        params: { folder_id: folderId, path, page, page_size: pageSize },
      })
    ) as Promise<any>
  },

  getFileInfo(folderId: number, path: string) {
    return deduped(`info:${folderId}:${path}`, () =>
      request.get('/files/info', {
        params: { folder_id: folderId, path },
      })
    ) as Promise<any>
  },

  getDownloadUrl(folderId: number, path: string) {
    return deduped(`dl:${folderId}:${path}`, () =>
      request.get('/files/download', {
        params: { folder_id: folderId, path },
      })
    ) as Promise<any>
  },

  getPreviewUrl(folderId: number, path: string) {
    return deduped(`preview:${folderId}:${path}`, () =>
      request.get('/files/preview', {
        params: { folder_id: folderId, path },
      })
    ) as Promise<any>
  },

  /** Build a proxy URL that streams the file through the Gateway (supports video/audio preview) */
  getProxyUrl(folderId: number, path: string, download = false) {
    const token = localStorage.getItem('token') || ''
    const base = `/api/files/proxy?folder_id=${folderId}&path=${encodeURIComponent(path)}`
    const sep = '&'
    return `${base}${download ? sep + 'download=1' : ''}&_t=${token}`
  },

  /** Prefetch file list for a given path (warm the cache) */
  prefetchList(folderId: number, path: string, page = 1, pageSize = 50) {
    const key = `list:${folderId}:${path}:${page}:${pageSize}`
    if (listCache.has(key)) return // already cached
    // Fire and forget — don't await
    this.listFiles(folderId, path, page, pageSize).catch(() => {})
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
