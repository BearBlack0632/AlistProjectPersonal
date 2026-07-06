import request from './request'

export const adminApi = {
  // Users
  getUsers(params?: { page?: number; page_size?: number; search?: string; role?: string; status?: string }) {
    return request.get('/admin/users', { params }) as Promise<any>
  },

  createUser(data: { username: string; password: string; email?: string; role?: string }) {
    return request.post('/admin/users', data) as Promise<any>
  },

  updateUser(id: number, data: { email?: string; role?: string; status?: string; password?: string }) {
    return request.put(`/admin/users/${id}`, data) as Promise<any>
  },

  deleteUser(id: number) {
    return request.delete(`/admin/users/${id}`) as Promise<any>
  },

  getUserPermissions(id: number) {
    return request.get(`/admin/users/${id}/permissions`) as Promise<any>
  },

  getUserLogs(id: number, params?: { page?: number; page_size?: number }) {
    return request.get(`/admin/users/${id}/logs`, { params }) as Promise<any>
  },

  getUserFolderAccess(id: number) {
    return request.get(`/admin/users/${id}/folder-access`) as Promise<any>
  },

  getUserPassword(id: number) {
    return request.get(`/admin/users/${id}/password`) as Promise<any>
  },

  // Folders
  getFolders(params?: { page?: number; page_size?: number; search?: string }) {
    return request.get('/admin/folders', { params }) as Promise<any>
  },

  createFolder(data: { name: string; alist_path: string; description?: string; is_public?: boolean; parent_id?: number; sort_order?: number; auto_gen_code?: boolean; code_max_uses?: number; code_expires_at?: string }) {
    return request.post('/admin/folders', data) as Promise<any>
  },

  updateFolder(id: number, data: any) {
    return request.put(`/admin/folders/${id}`, data) as Promise<any>
  },

  deleteFolder(id: number) {
    return request.delete(`/admin/folders/${id}`) as Promise<any>
  },

  getFolderVisibility(id: number) {
    return request.get(`/admin/folders/${id}/visibility`) as Promise<any>
  },

  setFolderVisibility(id: number, mode: string) {
    return request.put(`/admin/folders/${id}/visibility`, { mode }) as Promise<any>
  },

  getFolderFiles(id: number, params?: { page?: number; page_size?: number }) {
    return request.get(`/admin/folders/${id}/files`, { params }) as Promise<any>
  },

  // Access Codes
  getCodes(params?: { page?: number; page_size?: number }) {
    return request.get('/admin/codes', { params }) as Promise<any>
  },

  createCode(data: { folder_id: number; max_uses?: number; expires_at?: string }) {
    return request.post('/admin/codes', data) as Promise<any>
  },

  updateCode(id: number, data: { max_uses?: number; expires_at?: string; is_active?: boolean }) {
    return request.put(`/admin/codes/${id}`, data) as Promise<any>
  },

  deleteCode(id: number) {
    return request.delete(`/admin/codes/${id}`) as Promise<any>
  },

  getCodeStats(id: number) {
    return request.get(`/admin/codes/${id}/stats`) as Promise<any>
  },

  // Permissions
  createPermission(data: { user_id: number; folder_id: number; permission: string }) {
    return request.post('/admin/permissions', data) as Promise<any>
  },

  updatePermission(id: number, data: { permission: string }) {
    return request.put(`/admin/permissions/${id}`, data) as Promise<any>
  },

  deletePermission(id: number) {
    return request.delete(`/admin/permissions/${id}`) as Promise<any>
  },

  // Stats
  getStatsOverview() {
    return request.get('/admin/stats/overview') as Promise<any>
  },

  getUserStats(id: number) {
    return request.get(`/admin/stats/users/${id}`) as Promise<any>
  },

  getFolderStats(id: number) {
    return request.get(`/admin/stats/folders/${id}`) as Promise<any>
  },

  getLogs(params?: { page?: number; page_size?: number }) {
    return request.get('/admin/logs', { params }) as Promise<any>
  },

  // Storages
  getStorages() {
    return request.get('/admin/storages') as Promise<any>
  },

  createStorage(data: any) {
    return request.post('/admin/storages', data) as Promise<any>
  },

  updateStorage(id: number, data: any) {
    return request.put(`/admin/storages/${id}`, data) as Promise<any>
  },

  deleteStorage(id: number) {
    return request.delete(`/admin/storages/${id}`) as Promise<any>
  },

  // Baidu Netdisk OAuth
  getBaiduAuthUrl() {
    return request.get('/admin/baidu/auth') as Promise<any>
  },

  exchangeBaiduCode(code: string) {
    return request.post('/admin/baidu/callback', { code }) as Promise<any>
  },

  // Files
  uploadFile(file: File, path: string) {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('path', path)
    return request.post('/admin/files/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }) as Promise<any>
  },

  deleteFiles(names: string[], dir: string) {
    return request.delete('/admin/files', { data: { names, dir } }) as Promise<any>
  },

  // Settings
  getSettings() {
    return request.get('/admin/settings') as Promise<any>
  },

  updateSettings(settings: { key: string; value: string }[]) {
    return request.put('/admin/settings', { settings }) as Promise<any>
  },

  // Monitor
  getMonitorServices() {
    return request.get('/admin/monitor/services') as Promise<any>
  },

  getMonitorTunnel() {
    return request.get('/admin/monitor/tunnel') as Promise<any>
  },

  updateMonitorTunnel(data: { tunnel_url: string; tunnel_provider: string; tunnel_subdomain: string; tunnel_status: string }) {
    return request.put('/admin/monitor/tunnel', data) as Promise<any>
  },

  getMonitorAccess() {
    return request.get('/admin/monitor/access') as Promise<any>
  },

  // Tunnel control
  getTunnelStatus() {
    return request.get('/admin/monitor/tunnel/status') as Promise<any>
  },

  startTunnel() {
    return request.post('/admin/monitor/tunnel/start') as Promise<any>
  },

  stopTunnel() {
    return request.post('/admin/monitor/tunnel/stop') as Promise<any>
  },

  setTunnelAutoStart(autoStart: boolean) {
    return request.put('/admin/monitor/tunnel/auto-start', { auto_start: autoStart }) as Promise<any>
  },
}
