# ADR-002: 数据库选型

## 状态

待确认 (Pending) — 默认 SQLite 起步

## 背景

Gateway 需要一个关系型数据库来存储用户、权限、访问码、日志等数据。需要选择适合的数据库方案。

## 候选方案

1. **SQLite** — 嵌入式数据库，零配置，单文件存储
2. **MySQL** — 成熟的关系型数据库，生态丰富
3. **PostgreSQL** — 功能强大的开源关系型数据库

## 决策

**默认 SQLite 起步**，通过 GORM 抽象层支持后续切换到 MySQL/PostgreSQL。

## 理由

- SQLite 零配置、零依赖，适合初期开发和小规模部署
- GORM 提供 ORM 抽象层，切换数据库只需改 DSN 和驱动
- 用户规模 10 人以内时 SQLite 性能完全足够
- 后续如需多实例部署或高并发，可平滑切换

## 切换条件

当以下任一条件满足时，应切换到 MySQL/PostgreSQL：
- 并发用户超过 50
- 需要多实例部署 Gateway
- 需要数据库级别的读写分离

## 数据表概览

- `users` — 用户
- `folders` — 文件夹（Alist 路径映射）
- `access_codes` — 访问码
- `user_folder_permissions` — 用户-文件夹权限
- `groups` — 用户组
- `group_folder_permissions` — 用户组-文件夹权限
- `access_logs` — 访问日志
- `folder_visibility` — 文件夹可见性
- `settings` — 系统设置
