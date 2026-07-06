# BKsoftware UI 设计规范

> 本文档是 BKsoftware (Alist Gateway) 前端的统一 UI 设计标准。
> 所有页面和组件必须遵循本规范，确保视觉一致性和品牌可识别性。
> 技术栈：Vue 3 + Element Plus + Vite + TypeScript

---

## 1. 设计原则

| 原则 | 说明 |
|------|------|
| 功能效率优先 | 管理员需快速完成 CRUD 操作，减少视觉干扰 |
| 玻璃态美学 | 所有容器组件采用半透明毛玻璃效果，营造现代层次感 |
| 双主题一致性 | 黑红 / 白青两套主题必须保证文字始终清晰可读 |
| 响应式自适应 | 禁止固定列数布局，采用 CSS Grid `auto-fit + minmax` 方案 |
| 操作可预期 | 危险操作需二次确认，批量操作有明确反馈 |

---

## 2. 颜色方案

### 2.1 黑红主题（默认，`:root`）

| 变量名 | 色值 | 用途 |
|--------|------|------|
| `--color-primary` | `#e63946` | 主色 — 品牌红 |
| `--color-primary-dark` | `#b71c1c` | 主色深 — 渐变终点、按下态 |
| `--color-primary-light` | `#ff6b6b` | 主色浅 — 装饰光效 |
| `--color-success` | `#4caf50` | 成功状态 |
| `--color-warning` | `#ff9800` | 警告状态 |
| `--color-danger` | `#e63946` | 危险状态 |
| `--color-info` | `#9e9e9e` | 信息/中性状态 |
| `--bg-page` | `#000000` | 页面底色 — 纯黑不透明 |
| `--text-color` | `#f5f5f5` | 主文字 — 近白 |
| `--text-color-secondary` | `#b0b0b0` | 次要文字 — 灰 |
| `--text-color-placeholder` | `#666666` | 占位符文字 |
| `--text-color-accent` | `#e63946` | 强调文字 — 同主色 |

**玻璃态背景色（20% 透明度，纯黑底）**：

| 变量名 | 色值 | 用途 |
|--------|------|------|
| `--bg-color` | `rgba(0, 0, 0, 0.2)` | 通用玻璃背景 |
| `--bg-color-card` | `rgba(0, 0, 0, 0.2)` | 卡片玻璃背景 |
| `--bg-color-sidebar` | `rgba(0, 0, 0, 0.2)` | 侧边栏玻璃背景 |
| `--bg-color-header` | `rgba(0, 0, 0, 0.2)` | 顶栏玻璃背景 |
| `--bg-color-overlay` | `rgba(0, 0, 0, 0.2)` | 弹窗/下拉玻璃背景 |

**边框与阴影**：

| 变量名 | 色值 | 用途 |
|--------|------|------|
| `--border-color` | `rgba(230, 57, 70, 0.2)` | 主色边框 |
| `--border-color-light` | `rgba(255, 255, 255, 0.08)` | 弱分隔边框 |
| `--glass-border` | `rgba(255, 255, 255, 0.12)` | 玻璃组件边框 |
| `--glass-highlight` | `rgba(255, 255, 255, 0.06)` | 玻璃顶部高光线 |
| `--shadow` | `0 2px 8px 0 rgba(230,57,70,0.15), 0 1px 2px 0 rgba(0,0,0,0.3)` | 标准阴影 |
| `--shadow-md` | `0 4px 16px -1px rgba(230,57,70,0.2), 0 2px 4px -1px rgba(0,0,0,0.4)` | 中等阴影 |
| `--shadow-glow` | `0 0 20px rgba(230,57,70,0.3), 0 0 40px rgba(230,57,70,0.1)` | 发光阴影 |

### 2.2 白青主题（`body.theme-light-cyan`）

| 变量名 | 色值 | 用途 |
|--------|------|------|
| `--color-primary` | `#00acc1` | 主色 — 品牌青 |
| `--color-primary-dark` | `#00838f` | 主色深 |
| `--color-primary-light` | `#4dd0e1` | 主色浅 |
| `--bg-page` | `#f0f2f5` | 页面底色 — 浅灰 |
| `--text-color` | `#1a1a2e` | 主文字 — 深色 |
| `--text-color-secondary` | `#546e7a` | 次要文字 |
| `--border-color` | `rgba(0, 172, 193, 0.2)` | 主色边框 |
| `--border-color-light` | `rgba(0, 0, 0, 0.08)` | 弱分隔边框 |
| `--glass-border` | `rgba(0, 0, 0, 0.1)` | 玻璃组件边框 |

**玻璃态背景色（20% 透明度，白色底）**：

| 变量名 | 色值 |
|--------|------|
| `--bg-color-card` | `rgba(255, 255, 255, 0.2)` |
| `--bg-color-sidebar` | `rgba(255, 255, 255, 0.2)` |
| `--bg-color-header` | `rgba(255, 255, 255, 0.2)` |

### 2.3 亮色背景自适应（`body.light-bg`）

当管理员设置自定义背景图且背景亮度 > 0.4（相对亮度）时，自动添加 `light-bg` 类：

| 覆盖变量 | 色值 | 说明 |
|----------|------|------|
| `--text-color` | `#1a1a1a` | 强制深色文字保障可读性 |
| `--text-color-secondary` | `#555555` | 深色次要文字 |
| `--glass-border` | `rgba(0, 0, 0, 0.1)` | 暗色玻璃边框 |
| `--bg-color-card` | `rgba(255, 255, 255, 0.2)` | 白色玻璃卡片 |

**核心规则**：亮色背景下所有文字必须使用深色渲染，确保对比度。

### 2.4 滚动条

| 元素 | 黑红主题 | 白青主题 |
|------|----------|----------|
| 轨道 | `rgba(0, 0, 0, 0.3)` | `rgba(0, 0, 0, 0.05)` |
| 滑块 | `rgba(230, 57, 70, 0.4)` | `rgba(0, 172, 193, 0.3)` |
| 滑块 hover | `rgba(230, 57, 70, 0.6)` | `rgba(0, 172, 193, 0.5)` |
| 宽高 | `6px` | `6px` |

---

## 3. 字体规格

### 3.1 字体族

```css
font-family: 'SimHei', '黑体', 'Microsoft YaHei', '微软雅黑', sans-serif;
font-weight: bold; /* 全局默认加粗 */
```

### 3.2 字号体系

| 场景 | 字号 | 字重 | 备注 |
|------|------|------|------|
| Logo / 品牌名 | 20-22px | 900 | 渐变文字 + shimmer 动画 |
| 页面标题 | 20px | 600 | |
| 登录页标题 | 32px | 900 | 渐变文字 + shimmer 动画 |
| 统计数字 | 28px | 600 | Dashboard 卡片数值 |
| 卡片标题 | 16px | 600 | |
| 正文 / 表格 | 14px | 400（全局 bold 覆盖） | Element Plus 默认 |
| 辅助文字 / 标签 | 12px | 400 | |

### 3.3 特殊文字效果

**Logo 渐变 shimmer 动画**：

```css
background: linear-gradient(135deg, var(--text-color) 0%, var(--color-primary) 50%, var(--text-color) 100%);
background-size: 200% auto;
-webkit-background-clip: text;
-webkit-text-fill-color: transparent;
animation: shimmer 4s linear infinite;
```

---

## 4. 间距标准

基于 **4px** 基准：

| 场景 | 间距 |
|------|------|
| 卡片内 padding | 20px |
| 卡片之间间距 | 16-20px |
| 表单项之间 | Element Plus 默认（~22px） |
| 按钮之间 | 12px |
| 页面边距（管理后台） | 20px |
| 页面边距（用户面板） | 24px |
| Flex gap（水平元素） | 8-24px（视场景） |

---

## 5. 圆角系统

| 变量名 | 值 | 用途 |
|--------|------|------|
| `--radius-sm` | `4px` | 小元素（tag 等） |
| `--radius` | `8px` | 按钮、输入框、菜单项 |
| `--radius-md` | `12px` | 卡片、对话框 |
| `--radius-lg` | `16px` | 大容器 |

---

## 6. 玻璃态组件规范

### 6.1 核心参数

| 属性 | 黑红主题 | 白青主题 |
|------|----------|----------|
| 背景色 | `rgba(0, 0, 0, 0.2)` | `rgba(255, 255, 255, 0.2)` |
| 透明度 | **统一 20%** | **统一 20%** |
| 模糊半径 | `20px` | `20px` |
| 边框 | `rgba(255, 255, 255, 0.12)` | `rgba(0, 0, 0, 0.1)` |
| 顶部高光 | `inset 0 1px 0 rgba(255, 255, 255, 0.06)` | `inset 0 1px 0 rgba(255, 255, 255, 0.5)` |

### 6.2 通用玻璃 mixin

```css
.glass-component {
  background: var(--bg-color-card);
  border: 1px solid var(--glass-border);
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  box-shadow: 0 4px 30px rgba(0, 0, 0, 0.1),
              inset 0 1px 0 var(--glass-highlight);
  border-radius: var(--radius-md, 12px);
  color: var(--text-color);
}
```

**注意**：`backdrop-filter` 必须写在 `-webkit-backdrop-filter` 之后（CSS 规范要求）。

### 6.3 适用组件清单

以下组件均应用玻璃态样式：

- `el-card` — 卡片容器
- `el-dialog` — 对话框
- `el-message-box` — 确认弹框
- `el-select-dropdown` — 下拉菜单
- `el-dropdown-menu` — 下拉选项
- `el-popover` — 弹出框
- `el-input__wrapper` — 输入框（8px 模糊）
- `el-table` — 表格（8px 模糊）
- `el-tag` — 标签（8px 模糊）
- 侧边栏、顶栏 — 布局容器

---

## 7. 布局结构

### 7.1 管理后台（AdminLayout）

```
┌─────────────────────────────────────────────────────┐
│  Header (60px) — 玻璃态                              │
│  [折叠] [面包屑]           [返回前台] [主题] [语言] [用户] │
├──────────┬──────────────────────────────────────────┤
│ Sidebar  │  Main Content                            │
│ (220px)  │  (padding: 默认)                          │
│ 玻璃态   │                                          │
│          │  ┌──────────────────────────────────┐    │
│ Logo区   │  │  页面内容 (el-card 玻璃态)       │    │
│ ─────── │  │                                  │    │
│ 导航菜单 │  │                                  │    │
│ · 仪表盘 │  └──────────────────────────────────┘    │
│ · 用户   │                                          │
│ · 文件夹 │                                          │
│ · 访问码 │                                          │
│ · 存储   │                                          │
│ · 监控   │                                          │
│ · 日志   │                                          │
│ · 设置   │                                          │
└──────────┴──────────────────────────────────────────┘
```

**关键参数**：
- 侧边栏展开：`220px`，折叠：`64px`（仅图标）
- 侧边栏玻璃态 + 右侧发光边线（主色渐变，opacity 0.4）
- 活动菜单项：主色背景 20% + 左侧 3px 主色指示条 + 发光阴影
- 面包屑最后一项使用主色高亮

### 7.2 用户面板（UserLayout）

```
┌─────────────────────────────────────────────────────┐
│  Header (60px) — 玻璃态                              │
│  [Logo] [文件] [访问码] [我的日志]    [主题] [语言] [用户] │
├─────────────────────────────────────────────────────┤
│  Main Content (全宽，透明背景)                        │
│                                                     │
│  ┌─────────────────────────────────────────────┐    │
│  │  页面内容 (el-card 玻璃态)                   │    │
│  └─────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────┘
```

**关键参数**：
- 水平导航菜单，活动项底部 2px 主色下划线
- 无侧边栏，全宽内容区

### 7.3 登录 / 注册页

```
┌─────────────────────────────────────────────────────┐
│  全屏黑色背景 + 粒子动画                              │
│                                                     │
│          ┌──────────────────────┐                   │
│          │   BKsoftware (渐变)  │                   │
│          │   副标题 (次要色)    │                   │
│          │                      │                   │
│          │   [用户名输入框]      │                   │
│          │   [密码输入框]        │                   │
│          │                      │                   │
│          │   [ 登录按钮 (渐变) ] │                   │
│          │                      │                   │
│          │   还没有账号？注册    │                   │
│          └──────────────────────┘                   │
│                                                     │
│  背景：3个模糊光晕圆 (主色系, blur 80px, opacity 0.3) │
└─────────────────────────────────────────────────────┘
```

**关键参数**：
- 卡片宽度：`420px`，垂直水平居中
- 背景光晕：`pulse-glow` 动画，6-8s 周期
- 登录按钮：主色渐变背景，hover 时发光 + 上移 1px

---

## 8. 组件库规范

### 8.1 按钮（el-button）

**默认按钮（玻璃态）**：

| 属性 | 黑红主题 | 白青主题 |
|------|----------|----------|
| 背景 | `rgba(255, 255, 255, 0.06)` | `rgba(0, 0, 0, 0.04)` |
| 边框 | `var(--glass-border)` | `rgba(0, 0, 0, 0.12)` |
| 文字 | `var(--text-color)` | `var(--text-color)` |
| 模糊 | `blur(8px)` | `blur(8px)` |

**hover 状态**：背景加深，边框变主色，文字变主色

**主按钮（primary）**：

```css
background: linear-gradient(135deg, var(--color-primary), var(--color-primary-dark));
border: none;
```

**hover**：发光阴影 `0 0 20px rgba(主色, 0.4)` + `translateY(-1px)`

### 8.2 输入框（el-input）

| 属性 | 黑红主题 | 白青主题 |
|------|----------|----------|
| 背景 | `rgba(255, 255, 255, 0.06)` | `rgba(0, 0, 0, 0.04)` |
| 边框 | `var(--glass-border)` | `rgba(0, 0, 0, 0.12)` |
| 文字 | `var(--text-color)` | `var(--text-color)` |
| 模糊 | `blur(8px)` | `blur(8px)` |
| box-shadow | `none` | `none` |

### 8.3 表格（el-table）

| CSS 变量 | 黑红主题 | 白青主题 |
|----------|----------|----------|
| `--el-table-bg-color` | `transparent` | `transparent` |
| `--el-table-header-bg-color` | `var(--glass-bg)` | `var(--glass-bg)` |
| `--el-table-row-hover-bg-color` | `rgba(230, 57, 70, 0.1)` | `rgba(0, 172, 193, 0.08)` |
| `--el-table-border-color` | `var(--border-color-light)` | `var(--border-color-light)` |
| `--el-table-text-color` | `var(--text-color)` | `var(--text-color)` |

**斑马纹行**：`rgba(255, 255, 255, 0.03)` / 白青 `rgba(0, 0, 0, 0.02)`
**斑马纹 hover**：`rgba(230, 57, 70, 0.08)` / 白青 `rgba(0, 172, 193, 0.06)`

**规范**：
- 启用 `stripe` 属性
- 使用 `v-loading` 加载态
- 空状态使用 `el-empty`

### 8.4 卡片（el-card）

```css
.el-card {
  background: var(--bg-color-card) !important;
  border: 1px solid var(--glass-border) !important;
  backdrop-filter: blur(20px);
  border-radius: var(--radius-md, 12px) !important;
  box-shadow: 0 4px 30px rgba(0, 0, 0, 0.1),
              inset 0 1px 0 var(--glass-highlight) !important;
}
```

### 8.5 对话框（el-dialog）

```css
.el-dialog {
  background: var(--bg-color-overlay) !important;
  border: 1px solid var(--glass-border) !important;
  backdrop-filter: blur(20px);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2),
              inset 0 1px 0 var(--glass-highlight) !important;
}
```

### 8.6 标签（el-tag）

| 属性 | 黑红主题 | 白青主题 |
|------|----------|----------|
| 背景 | `rgba(255, 255, 255, 0.08)` | `rgba(0, 0, 0, 0.05)` |
| 边框 | `rgba(255, 255, 255, 0.12)` | `rgba(0, 0, 0, 0.1)` |
| 模糊 | `blur(8px)` | `blur(8px)` |

### 8.7 导航菜单项

**侧边栏菜单（AdminLayout）**：

| 状态 | 样式 |
|------|------|
| 默认 | `color: var(--text-color-secondary)`, 透明背景 |
| hover | `color: var(--text-color)`, `background: rgba(主色, 0.12)` |
| 活动 | `color: var(--text-color)`, `background: rgba(主色, 0.2)`, 左侧 3px 主色指示条 + 发光阴影 |

**水平菜单（UserLayout）**：

| 状态 | 样式 |
|------|------|
| 默认 | `color: var(--text-color-secondary)`, 透明下划线 |
| hover | `color: var(--color-primary)`, 无背景 |
| 活动 | `color: var(--color-primary)`, 底部 2px 主色下划线 |

### 8.8 下拉菜单

```css
.el-dropdown-menu {
  background: var(--bg-color-overlay);
  border: 1px solid var(--glass-border);
  backdrop-filter: blur(20px);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15),
              inset 0 1px 0 var(--glass-highlight);
}
.el-dropdown-menu__item:hover {
  background: rgba(230, 57, 70, 0.15); /* 黑红主题 */
  background: rgba(0, 172, 193, 0.12); /* 白青主题 */
}
```

---

## 9. 背景粒子动画系统

全局粒子效果在 `App.vue` 中实现，分四层：

| 层级 | 数量 | 尺寸 | 动画 | 说明 |
|------|------|------|------|------|
| 小点粒子 | 40 | 1-5px | `float-particle` 10-25s | 基础闪烁 |
| 发光粒子 | 15 | 4-10px | `float-particle` + `particle-pulse` 14-26s | 脉冲放大 |
| 漂移粒子 | 8 | 6-14px | `float-drift` 25-45s | 横向漂移 + blur |
| 星尘 | 20 | 0.5-2.5px | `float-dust` 6-14s | 快速上升 |

**颜色**：跟随 `var(--color-primary)`，带主色发光 `box-shadow`。

**关键帧动画**：

| 名称 | 效果 |
|------|------|
| `sparkle` | 缩放 0→1→0 + 透明度变化 |
| `shimmer` | 背景位移 200% 循环（Logo 渐变流动） |
| `pulse-glow` | box-shadow 扩散收缩 |
| `float-particle` | 从底部上升到顶部 + 旋转 720° |
| `float-drift` | 上升 + 横向 S 形漂移 |
| `float-dust` | 快速短距离上升 |

---

## 10. 交互状态

### 10.1 悬停（hover）

| 组件 | hover 效果 |
|------|-----------|
| 按钮（default） | 背景加深 → `rgba(255,255,255,0.1)`，边框 → 主色，文字 → 主色 |
| 按钮（primary） | 发光阴影 + `translateY(-1px)` |
| 菜单项 | 背景 → `rgba(主色, 0.12)`，文字 → 主色 |
| 表格行 | 背景 → `rgba(主色, 0.1)` |
| 用户信息 | 文字 → 主色 |
| 图标按钮 | 颜色 → 主色 |
| 链接 | 文字装饰下划线 |
| 滚动条滑块 | 颜色加深 |

### 10.2 点击 / 按下

| 组件 | 效果 |
|------|------|
| 主按钮 | 渐变背景 + 发光反馈 |
| 菜单项 | 活动态：主色背景 20% + 左侧指示条 |
| 文件网格项 | `background: rgba(230, 57, 70, 0.08)` |

### 10.3 选中 / 活动

| 组件 | 效果 |
|------|------|
| 导航菜单 | 活动项主色背景 + 指示条 + 发光 |
| 视图切换按钮 | `type="primary"` 高亮 |
| Tab / 面包屑末项 | 主色文字 |

### 10.4 禁用

| 组件 | 效果 |
|------|------|
| 按钮 | Element Plus 默认禁用态（opacity 降低） |
| 输入框 | Element Plus 默认禁用态 |
| 菜单项 | Element Plus 默认禁用态 |

### 10.5 加载态

| 场景 | 方式 |
|------|------|
| 表格数据加载 | `v-loading` 指令覆盖表格区域 |
| 按钮操作 | `:loading="true"` 按钮 loading 状态 |
| 页面首次加载 | `el-skeleton` 骨架屏（建议） |

---

## 11. 响应式设计要求

### 11.1 核心原则

**禁止使用固定列数**（如 `el-col :span="6"`），必须采用 CSS Grid 自适应方案：

```css
/* 统计卡片网格 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

/* 文件网格视图 */
.grid-view {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 16px;
}
```

### 11.2 断点参考

| 断点 | 宽度 | 适配策略 |
|------|------|----------|
| xs | < 768px | 侧边栏折叠，文件网格 2 列 |
| sm | 768-992px | 侧边栏折叠，文件网格 3 列 |
| md | 992-1200px | 侧边栏展开，文件网格 4 列 |
| lg | > 1200px | 侧边栏展开，文件网格 5-6 列 |

### 11.3 布局尺寸

| 元素 | 尺寸 |
|------|------|
| 侧边栏展开 | `220px` |
| 侧边栏折叠 | `64px` |
| 顶栏高度 | `60px` |
| 登录卡片宽度 | `420px` |

---

## 12. 页面清单与路由

### 12.1 管理后台

| 页面 | 路由 | 核心组件 |
|------|------|----------|
| 仪表盘 | `/admin/dashboard` | 统计卡片 Grid + 最近活动表格 |
| 用户管理 | `/admin/users` | el-table + 搜索 + CRUD 对话框 |
| 文件夹管理 | `/admin/folders` | el-table + 新建/编辑对话框 |
| 访问码管理 | `/admin/codes` | el-table + 生成对话框 + 状态标签 |
| 存储管理 | `/admin/storages` | el-table + 配置对话框 |
| 网站监控 | `/admin/monitor` | 服务状态 + 隧道信息 |
| 访问日志 | `/admin/logs` | el-table + 时间筛选 |
| 系统设置 | `/admin/settings` | el-form 分区表单 |

### 12.2 用户面板

| 页面 | 路由 | 核心组件 |
|------|------|----------|
| 登录 | `/login` | 居中玻璃卡片 + 背景光晕 |
| 注册 | `/register` | 居中玻璃卡片 |
| 文件浏览 | `/files` | 面包屑 + 列表/网格切换 + 分页 |
| 文件预览 | `/files/preview` | 图片/视频/文档预览 |
| 访问码 | `/access` | 解锁表单 + 已解锁列表 |
| 个人中心 | `/profile` | 信息表单 + 修改密码 |
| 我的日志 | `/my-logs` | el-table + 时间筛选 |

---

## 13. 品牌标识

| 项目 | 规范 |
|------|------|
| 品牌名 | **BKsoftware**（统一使用，不使用 Alist Gateway） |
| Logo 样式 | 渐变文字 + shimmer 动画（详见 3.3 节） |
| Favicon | `/favicon.jpg` |
| 标题 | `<title>BKSOFT</title>` |

---

## 14. 管理员外观自定义

管理员可在系统设置中配置以下外观参数，前端动态应用：

| 参数 | 应用方式 |
|------|----------|
| `background_image` | `document.body.style.backgroundImage` + `cover/center/fixed` |
| `primary_color` | `document.documentElement.style.setProperty('--color-primary', value)` |
| `custom_css` | 动态创建 `<style>` 标签注入 |

**背景亮度检测**：设置背景图后自动检测亮度，亮度 > 0.4 时添加 `light-bg` 类切换深色文字。

---

## 15. 操作反馈规范

| 操作类型 | 反馈方式 |
|----------|----------|
| 创建/编辑成功 | `ElMessage.success()` |
| 删除确认 | `ElMessageBox.confirm()` — 玻璃态弹框 |
| 表单校验失败 | `ElMessage.warning()` + 字段标红 |
| 网络错误 | `ElMessage.error()` |
| 耗时操作 | 按钮 `:loading="true"` |
| 登录成功 | `ElMessage.success()` + 路由跳转 |

---

## 16. 图标方案

使用 `@element-plus/icons-vue`，常用映射：

| 场景 | 图标 |
|------|------|
| 文件夹 | `Folder` / `FolderOpened` |
| 文件 | `Document` |
| 下载 | `Download` |
| 预览 | `View` |
| 删除 | `Delete` |
| 编辑 | `Edit` |
| 搜索 | `Search` |
| 用户 | `User` / `UserFilled` |
| 设置 | `Setting` |
| 访问码 | `Key` / `Lock` |
| 日志 | `Document` / `Notebook` |
| 仪表盘 | `DataBoard` |
| 存储 | `Box` |
| 监控 | `DataLine` |
| 折叠/展开 | `Fold` / `Expand` |
| 主题切换 | `Moon` / `Sunny` |
| 返回 | `Back` |
