# Alist 百度网盘资源整合项目 — 任务清单

## 架构方案

**中间层代理 + Alist API**：Alist 作为底层存储引擎运行（配置百度网盘 Driver），上层自建独立后端服务 + 前端，通过 Alist Open API 管理存储和用户。

```
用户浏览器 → Vue 3 前端 → Gateway (Go + Gin) → Alist API (localhost:5244)
                                                      ↓
                                                 百度网盘 Storage
```

**技术栈**：Go + Gin + GORM + SQLite (后端) / Vue 3 + Vite + TypeScript (前端) / Alist (底层引擎) / Docker Compose (部署)

---

## Phase 0: 项目基础设施搭建 [DONE]

### 0.1 初始化项目仓库 [DONE]
- [x] 初始化 Git 仓库，配置 `.gitignore`
- [x] 创建项目目录结构 (`server/` `web/` `alist/` `docker/` `.scratch/` `docs/adr/`)
- [x] 配置 Go module (`server/go.mod`)
- [x] 创建 `docker-compose.yml`（Alist + 自建后端 + 前端）
- [x] 创建 `.env.example` 环境变量模板

### 0.2 开发环境搭建
- [ ] 安装 Go 环境，执行 `cd server && go mod tidy`
- [ ] 下载并部署 Alist（本地运行，端口 5244）
- [ ] 配置 Alist 百度网盘 Storage（至少一个测试挂载）
- [ ] 获取 Alist API Token
- [ ] 数据库初始化（SQLite 起步）

### 0.3 项目规范 [DONE]
- [x] 更新 `CONTEXT.md` 补充新领域术语（Gateway、访问码、权限、可见性等）
- [x] 创建 ADR-001: 中间层代理架构选型
- [x] 创建 ADR-002: 数据库选型（SQLite 起步）
- [x] 创建 ADR-003: 前端框架选型（Vue 3 + Vite + TypeScript）

---

## Phase 1: Alist 底层存储配置

### 1.1 百度网盘 Storage 配置
- [ ] 在 Alist 中配置百度网盘 Driver（需要百度开发者账号 + OAuth 授权）
- [ ] 规划挂载路径结构（如 `/baidu/资源分类A/`, `/baidu/资源分类B/`）
- [ ] 验证文件列表、下载、预览功能正常
- [ ] 配置 Alist 全局设置（匿名访问关闭、Guest 用户禁用等）

### 1.2 Alist API 验证
- [ ] 测试文件系统 API：`/api/fs/list` `/api/fs/get` `/api/fs/mkdir` `/api/fs/put` `/api/fs/remove` `/api/fs/rename` `/api/fs/copy`
- [ ] 测试用户管理 API：`/api/admin/user/list` `/api/admin/user/create` `/api/admin/user/update` `/api/admin/user/delete`
- [ ] 测试 Storage 管理 API：`/api/admin/storage/list` `/api/admin/storage/create` `/api/admin/storage/update` `/api/admin/storage/delete`
- [ ] 记录所有 API 的响应格式和限制到文档

---

## Phase 2: 自建后端 — 核心数据模型

### 2.1 数据库 Schema 设计
- [ ] 用户表 `users` — id, username, password_hash, email, role(admin/user), is_active, created_at, updated_at
- [ ] 文件夹表 `folders` — id, name, alist_mount_path, description, is_public, parent_id, sort_order, created_at
- [ ] 访问码表 `access_codes` — id, code(唯一), folder_id, max_uses, expires_at, is_active, created_by, created_at
- [ ] 用户-文件夹权限表 `user_folder_permissions` — id, user_id, folder_id, permission(read/write/admin), granted_by, created_at
- [ ] 用户组表 `groups` + `group_folder_permissions`（可选，批量授权）
- [ ] 访问日志表 `access_logs` — id, user_id, folder_id, action(list/download/upload), file_path, ip_address, created_at
- [ ] 文件夹可见性表 `folder_visibility` — id, folder_id, visible_to_type(all/authenticated/code_only), created_at
- [ ] 系统设置表 `settings` — id, key, value, description

### 2.2 ORM 与数据库迁移
- [ ] 集成 GORM，定义所有 Model
- [ ] 编写 AutoMigrate 初始化逻辑
- [ ] 初始化种子数据（默认管理员账号）

---

## Phase 3: 自建后端 — 用户认证系统

### 3.1 用户注册与登录
- [ ] `POST /api/auth/register` — 用户注册（管理员可开放/关闭注册）
- [ ] `POST /api/auth/login` — 用户登录，返回 JWT
- [ ] `POST /api/auth/logout` — 登出（可选 token 黑名单）
- [ ] `GET /api/auth/me` — 获取当前用户信息
- [ ] JWT 中间件：token 签发、验证、刷新

### 3.2 密码安全
- [ ] 密码 bcrypt 加密存储
- [ ] 密码强度校验
- [ ] 可选：登录失败次数限制 + 锁定

---

## Phase 4: 自建后端 — 管理员功能

### 4.1 用户管理 CRUD
- [ ] `GET /api/admin/users` — 用户列表（分页、搜索、筛选）
- [ ] `POST /api/admin/users` — 创建用户
- [ ] `PUT /api/admin/users/:id` — 编辑用户（角色、状态、权限）
- [ ] `DELETE /api/admin/users/:id` — 删除/禁用用户
- [ ] `GET /api/admin/users/:id/permissions` — 查看用户权限详情
- [ ] `GET /api/admin/users/:id/logs` — 查看用户使用日志

### 4.2 文件夹/资源管理 CRUD
- [ ] `GET /api/admin/folders` — 文件夹列表（树形结构）
- [ ] `POST /api/admin/folders` — 创建文件夹映射（关联 Alist 挂载路径）
- [ ] `PUT /api/admin/folders/:id` — 编辑文件夹信息
- [ ] `DELETE /api/admin/folders/:id` — 删除文件夹映射
- [ ] `GET /api/admin/folders/:id/visibility` — 查看文件夹对谁可见
- [ ] `GET /api/admin/folders/:id/files` — 通过 Alist API 代理获取文件列表

### 4.3 访问码管理
- [ ] `POST /api/admin/codes` — 生成访问码（绑定文件夹、设置有效期/使用次数）
- [ ] `GET /api/admin/codes` — 访问码列表
- [ ] `PUT /api/admin/codes/:id` — 编辑访问码（禁用/延期）
- [ ] `DELETE /api/admin/codes/:id` — 删除访问码
- [ ] `GET /api/admin/codes/:id/stats` — 访问码使用统计

### 4.4 权限分配
- [ ] `POST /api/admin/permissions` — 给用户/组分配文件夹权限
- [ ] `DELETE /api/admin/permissions/:id` — 撤销权限
- [ ] `PUT /api/admin/permissions/:id` — 修改权限级别
- [ ] 批量权限操作（批量授权用户到文件夹）

### 4.5 使用统计与审计
- [ ] `GET /api/admin/stats/overview` — 总览（用户数、文件夹数、访问量）
- [ ] `GET /api/admin/stats/users/:id` — 单用户使用详情（登录次数、下载量、活跃时间）
- [ ] `GET /api/admin/stats/folders/:id` — 文件夹访问统计（谁访问过、访问频率）
- [ ] `GET /api/admin/logs` — 全局操作日志（分页、筛选）

### 4.6 百度网盘资源管理（代理 Alist API）
- [ ] `POST /api/admin/storages` — 新增存储（代理 Alist Storage API）
- [ ] `PUT /api/admin/storages/:id` — 编辑存储配置
- [ ] `DELETE /api/admin/storages/:id` — 删除存储
- [ ] `GET /api/admin/storages` — 存储列表与状态
- [ ] `POST /api/admin/files/upload` — 代理上传文件到 Alist
- [ ] `DELETE /api/admin/files` — 代理删除 Alist 中的文件

---

## Phase 5: 自建后端 — 用户端功能

### 5.1 访问码解锁
- [ ] `POST /api/access/unlock` — 输入访问码解锁文件夹（校验有效性、记录使用次数）
- [ ] `GET /api/access/unlocked` — 当前已解锁的文件夹列表

### 5.2 文件浏览（代理 Alist）
- [ ] `GET /api/files/list?path=xxx` — 列出文件夹内容（仅返回用户有权限的）
- [ ] `GET /api/files/info?path=xxx` — 获取文件详情
- [ ] `GET /api/files/download?path=xxx` — 获取下载链接（代理 Alist 下载）
- [ ] `GET /api/files/preview?path=xxx` — 文件预览（图片/视频/文档）
- [ ] 权限过滤中间件：每个文件请求都校验用户是否有权访问

### 5.3 个人设置
- [ ] `PUT /api/user/profile` — 修改个人信息
- [ ] `PUT /api/user/password` — 修改密码
- [ ] `GET /api/user/logs` — 查看自己的访问日志

---

## Phase 6: 前端 — Vue 3 管理后台 + 用户面板

### 6.1 框架搭建
- [ ] 使用 `create-vue` 初始化项目（Vue 3 + TypeScript + Vite）
- [ ] 安装 Vue Router 4 + Pinia + Axios
- [ ] UI 组件库集成（Element Plus 或 Naive UI）
- [ ] HTTP 请求封装（JWT 拦截器 + 响应拦截）
- [ ] 配置 ESLint + Prettier

### 6.2 管理后台页面
- [ ] 仪表盘（总览统计）
- [ ] 用户管理页（列表 + 新增/编辑弹窗 + 权限分配）
- [ ] 文件夹管理页（树形展示 + CRUD + 可见性设置）
- [ ] 访问码管理页（列表 + 生成 + 统计）
- [ ] 存储管理页（Alist Storage 状态 + CRUD）
- [ ] 文件管理页（浏览 Alist 文件 + 上传/删除）
- [ ] 日志与统计页（用户日志 + 文件夹访问统计）
- [ ] 系统设置页（注册开关、全局配置）

### 6.3 用户面板页面
- [ ] 登录/注册页
- [ ] 访问码输入页（解锁文件夹入口）
- [ ] 文件浏览页（已解锁的文件夹树 + 文件列表）
- [ ] 文件预览/下载页
- [ ] 个人中心（个人信息 + 密码修改 + 访问记录）

---

## Phase 7: 权限中间件与安全

### 7.1 权限校验链
- [ ] 请求拦截中间件：JWT 解析 → 角色判断 → 文件夹权限校验
- [ ] 管理员角色：绕过所有文件夹权限检查
- [ ] 普通用户：检查 `user_folder_permissions` + 已解锁的访问码
- [ ] 匿名用户：仅允许访问码解锁接口和公开文件夹

### 7.2 安全措施
- [ ] CORS 配置
- [ ] Rate Limiting（API 限流）
- [ ] 输入校验与 SQL 注入防护
- [ ] 敏感操作审计日志
- [ ] Alist API Token 安全存储（环境变量，不入库）

---

## Phase 8: 部署与集成

### 8.1 Docker 化
- [ ] 编写后端 Dockerfile（多阶段构建）
- [ ] 编写前端 Dockerfile（构建 + Nginx 静态托管）
- [ ] 完善 `docker-compose.yml`（alist + server + web + db）
- [ ] 配置 Nginx 反向代理（统一入口）

### 8.2 环境配置
- [ ] 环境变量管理（`.env` 文件模板）
- [ ] 生产环境配置检查清单

### 8.3 初始化脚本
- [ ] 首次启动自动创建管理员账号
- [ ] 自动检测 Alist 连接状态
- [ ] 自动初始化数据库表结构

---

## Phase 9: 测试与文档

### 9.1 测试
- [ ] 后端单元测试（权限逻辑、访问码校验）
- [ ] API 集成测试（各端点正常/异常流程）
- [ ] 前端基础功能测试

### 9.2 文档
- [ ] API 文档（Swagger/OpenAPI）
- [ ] 部署指南
- [ ] 管理员使用手册
- [ ] 用户访问码使用说明

---

## 执行顺序

```
Phase 0 [DONE] → Phase 1 → Phase 2 → Phase 3 → Phase 4 → Phase 5
    → Phase 6 → Phase 7 → Phase 8 → Phase 9
```

Phase 1-2 可并行，Phase 4 和 5 可并行，Phase 6 前端可在 API 就绪后快速推进。

## 待确认决策

1. ~~前端框架~~ → **已确认 Vue 3 + Vite + TypeScript**
2. **UI 组件库**：Element Plus 还是 Naive UI？
3. **数据库**：SQLite 起步还是直接 MySQL/PostgreSQL？
4. **用户组功能**：是否需要？（数据表已预留）
5. **WebDAV 支持**：是否对用户暴露？
6. **文件上传**：普通用户能否上传文件？
