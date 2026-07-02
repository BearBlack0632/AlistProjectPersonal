export interface User {
  id: number
  username: string
  email: string
  role: 'admin' | 'user'
  status: 'active' | 'disabled'
  created_at: string
  updated_at: string
}

export interface Folder {
  id: number
  name: string
  alist_path: string
  description: string
  is_public: boolean
  parent_id: number | null
  sort_order: number
  status: 'active' | 'disabled'
  created_at: string
  updated_at: string
}

export interface AccessCode {
  id: number
  code: string
  folder_id: number
  folder?: Folder
  max_uses: number
  used_count: number
  expires_at: string | null
  is_active: boolean
  created_by: number
  created_at: string
  updated_at: string
}

export interface AccessLog {
  id: number
  user_id: number | null
  user?: User
  folder_id: number | null
  folder?: Folder
  action: string
  file_path: string
  ip_address: string
  user_agent: string
  status_code: number
  created_at: string
}

export interface UserFolderPermission {
  id: number
  user_id: number
  user?: User
  folder_id: number
  folder?: Folder
  permission: 'read' | 'write' | 'admin'
  granted_by: number
  created_at: string
  updated_at: string
}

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

export interface PaginatedResponse<T> {
  total: number
  page: number
  size: number
  data: T[]
}

export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}
