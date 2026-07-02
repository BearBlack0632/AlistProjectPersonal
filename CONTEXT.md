# Alist Project Personal

Alist 是一个支持多存储的文件列表/WebDAV 程序，后端使用 Go + Gin，前端使用 Solidjs。
本项目在 Alist 之上构建了一个 **Gateway (网关层)**，提供访问码控制、用户权限管理和文件访问审计功能。

## Language

**Alist**:
支持多存储的文件列表/WebDAV 程序。
_Avoid_: 文件管理器, 网盘工具

**Storage (存储)**:
Alist 中的一个存储后端配置，可以是本地存储、阿里云盘、百度网盘等。
_Avoid_: 网盘, 挂载点

**Driver (驱动)**:
Storage 的具体实现，每种存储类型对应一个 Driver。
_Avoid_: 插件, 适配器

**Mount Path (挂载路径)**:
Storage 在 Alist 文件系统中的访问路径。
_Avoid_: 目录, 文件夹路径

**WebDAV**:
一种基于 HTTP 的文件管理协议，Alist 原生支持。

**Token**:
JWT 认证令牌，用于 API 鉴权，默认 48 小时过期。

**Gateway (网关)**:
本项目自建的中间层服务，位于用户与 Alist 之间，负责用户认证、权限校验、访问码管理和请求代理。
_Avoid_: 代理, 中间件

**Access Code (访问码)**:
一段由管理员生成的唯一字符串，用户输入后可解锁对应文件夹的访问权限。可设置有效期和使用次数上限。
_Avoid_: 提取码, 分享码, 口令

**Folder (文件夹)**:
Gateway 中对 Alist Mount Path 下目录的逻辑映射，是权限管理的基本单位。一个 Folder 关联一个 Alist 路径。
_Avoid_: 目录, 资源

**Permission (权限)**:
用户对 Folder 的访问级别，分为 read（只读）、write（读写）、admin（管理）。
_Avoid_: 角色, 权限组

**Visibility (可见性)**:
Folder 的可见模式：`all`（所有人可见）、`authenticated`（登录用户可见）、`code_only`（需访问码解锁后可见）。

**Access Log (访问日志)**:
记录用户对文件的每一次操作（列出、下载、上传），包含用户、时间、IP 等信息，用于审计和统计。

**User Group (用户组)**:
用户的逻辑分组，可将权限批量分配给用户组，组内所有用户自动继承权限。

## Relationships

- 一个 **Alist** 实例包含多个 **Storage**
- 每个 **Storage** 使用一个 **Driver** 实现
- 每个 **Storage** 有一个唯一的 **Mount Path**
- **WebDAV** 通过 **Mount Path** 访问 **Storage** 中的文件
- 一个 **Gateway** 管理多个 **Folder**，每个 **Folder** 映射到一个 Alist **Mount Path** 下的路径
- 一个 **User** 可拥有多个 **Folder** 的 **Permission**
- 一个 **Access Code** 绑定一个 **Folder**，解锁后授予用户对该 Folder 的 read 权限
- 一个 **User Group** 可拥有多个 **Folder** 的 **Permission**，组内用户继承
- 每次文件操作产生一条 **Access Log**

## Architecture

```
用户浏览器 → Vue 3 前端 → Gateway (Go + Gin) → Alist API (localhost:5244)
                                                      ↓
                                                 百度网盘 Storage
```

- **前端**: Vue 3 + Vite + TypeScript + Element Plus/Naive UI
- **后端**: Go + Gin + GORM + SQLite (可切 MySQL/PostgreSQL)
- **底层引擎**: Alist (独立部署，端口 5244)

## Flagged ambiguities

- "网盘" — 可能指 Storage 本身，也可能指远程存储服务（如阿里云盘），resolved: 使用 **Storage** 指代 Alist 中的配置，使用具体名称（如阿里云盘、百度网盘）指代远程服务。
- "文件夹" — 在 Alist 语境中指 Mount Path 下的目录，在 Gateway 语境中指逻辑 **Folder** 实体。resolved: 使用 **Folder** 指代 Gateway 中的权限管理单位，使用"目录"或"路径"指代 Alist 中的物理目录。
