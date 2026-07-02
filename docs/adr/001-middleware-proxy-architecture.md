# ADR-001: 中间层代理架构选型

## 状态

已确认 (Accepted)

## 背景

本项目需要在 Alist 之上增加访问码控制、用户权限管理和使用审计功能。需要选择一种架构方案来实现这些自定义功能。

## 候选方案

1. **Fork Alist 源码改造** — 直接修改 Alist 源码，在其用户系统和文件系统上增加访问码/权限控制层
2. **中间层代理 + Alist API** — 独立开发后端服务，通过 Alist Open API 管理存储和用户，前端完全自研
3. **反向代理 + Alist 插件** — 在 Alist 前面加一层反向代理，拦截请求做权限校验

## 决策

选择 **方案 2：中间层代理 + Alist API**。

```
用户浏览器 → Vue 3 前端 → Gateway (Go + Gin) → Alist API (localhost:5244)
                                                      ↓
                                                 百度网盘 Storage
```

## 理由

- **解耦**：Gateway 与 Alist 完全解耦，Alist 升级不影响自定义逻辑
- **灵活性**：前端完全自研，不受 Alist 前端（SolidJS）限制
- **可维护性**：自定义业务逻辑集中在 Gateway，代码边界清晰
- **可替换性**：底层存储引擎可替换（不限于 Alist）
- **独立部署**：Gateway 和 Alist 可独立扩缩容

## 代价

- 需要自行实现文件列表、下载等代理接口
- 多一跳网络延迟（Gateway → Alist）
- 需要维护两套服务

## 技术栈

- 后端：Go + Gin + GORM
- 前端：Vue 3 + Vite + TypeScript
- 数据库：SQLite（起步），可切 MySQL/PostgreSQL
- 部署：Docker Compose
