# ADR-003: 前端框架选型

## 状态

已确认 (Accepted)

## 背景

Gateway 需要自建前端，包含管理后台和用户面板两部分。需要选择前端框架。

## 候选方案

1. **SolidJS** — 与 Alist 原生前端一致
2. **Vue 3** — 生态成熟，学习曲线平缓
3. **React** — 社区最大，组件库丰富

## 决策

选择 **Vue 3 + Vite + TypeScript**。

## 理由

- Vue 3 组合式 API 适合中后台应用开发
- Vite 构建速度快，开发体验好
- TypeScript 提供类型安全
- Element Plus / Naive UI 等组件库成熟，适合管理后台
- 团队对 Vue 更熟悉（用户选择）

## 技术栈

- 框架：Vue 3 (Composition API)
- 构建：Vite
- 语言：TypeScript
- 路由：Vue Router 4
- 状态管理：Pinia
- HTTP：Axios
- UI 组件库：Element Plus 或 Naive UI（待确认）
- 代码规范：ESLint + Prettier

## 页面结构

### 管理后台（Admin）
- 仪表盘、用户管理、文件夹管理、访问码管理、存储管理、文件管理、日志统计、系统设置

### 用户面板（User）
- 登录/注册、访问码输入、文件浏览、文件预览/下载、个人中心
