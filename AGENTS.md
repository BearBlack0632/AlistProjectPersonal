# Alist Project Personal

Alist — 支持多存储的文件列表/WebDAV 程序。后端 Go + Gin，前端 Solidjs。

本项目在 Alist 之上构建 **Gateway (网关层)**，提供访问码控制、用户权限管理和文件访问审计功能。

## Architecture

```
用户浏览器 → Vue 3 前端 → Gateway (Go + Gin) → Alist API (localhost:5244)
                                                      ↓
                                                 百度网盘 Storage
```

## Project structure

```
/
├── server/          ← Gateway 后端 (Go + Gin + GORM + SQLite)
├── web/             ← Gateway 前端 (Vue 3 + Vite + TypeScript)
├── alist/           ← Alist 程序（独立部署）
├── docker/          ← 部署配置
├── docs/
│   ├── adr/         ← 架构决策记录
│   └── agents/      ← Agent 配置文档
├── .scratch/        ← Issue 跟踪 (按功能分目录)
├── CONTEXT.md       ← 领域术语表
├── AGENTS.md        ← 本文件
├── docker-compose.yml
└── .env.example
```

## Tech stack

- **后端**: Go + Gin + GORM + SQLite
- **前端**: Vue 3 + Vite + TypeScript + Element Plus/Naive UI
- **底层引擎**: Alist (独立部署，端口 5244)
- **部署**: Docker Compose

## Agent skills

### Issue tracker

使用本地 markdown 文件作为问题跟踪器，issue 存放在 `.scratch/<feature>/` 目录下。 See `docs/agents/issue-tracker.md`.

### Triage labels

使用 5 个规范分类标签：needs-triage、needs-info、ready-for-agent、ready-for-human、wontfix。 See `docs/agents/triage-labels.md`.

### Domain docs

单上下文布局 — 根目录 `CONTEXT.md` + `docs/adr/` 存放架构决策记录。 See `docs/agents/domain.md`.
