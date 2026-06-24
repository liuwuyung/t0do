# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

T0Do — 基于 Wails v2 (Go) + Vue 3 + TypeScript 的轻量级桌面待办事项应用。

## 技术栈

- **前端**: Vue 3 + TypeScript + Vite 6
- **桌面端**: Wails v2 (Go)，提供原生窗口管理，只做windows平台程序，不考虑其他平台
- **存储**: localStorage（浏览器本地存储），无后端服务
- **样式**: CSS3 + CSS Variables + 全内联样式（无 CSS 框架）

## 项目结构

```
main.go              # Wails 应用入口，窗口配置
app.go               # Go App struct，绑定到前端的 7 个方法
wails.json           # Wails 项目配置
go.mod               # Go 模块定义
src/
  App.vue            # 唯一组件，含 template/script/style
  main.ts            # 应用入口（createApp）
  utils/version.ts   # 版本信息管理
wailsjs/             # 自动生成的 Wails TypeScript 绑定
version.json         # 版本信息源文件
```

## 开发命令

| 命令                    | 用途                                    |
| ----------------------- | --------------------------------------- |
| `npm run dev`           | 启动 Vite 开发服务器（前端独立开发）    |
| `npm run build`         | 构建前端产物到 dist/                    |
| `wails dev`             | 启动 Wails 桌面开发模式（自动管理前端） |
| `wails build`           | 构建生产版桌面应用                      |
| `wails generate module` | 重新生成前端绑定（修改 app.go 后执行）  |

## 架构要点

- **单组件架构**：全部 UI 和逻辑在 `App.vue` 中（~1300 行），无组件拆分、无路由、无状态管理库
- **窗口管理**：窗口初始高度 56px（仅标题栏），展开后 570px（宽 400px），Go 端通过 Wails runtime API 控制
- **Go 绑定方法**（[app.go](app.go) 暴露 7 个方法）：
  - `SetWindowAlwaysOnTop` / `SetWindowNormalLevel` — 窗口层级控制
  - `ToggleExpanded` — 窗口展开/收缩
  - `ToggleWindow` — 显示/隐藏窗口到托盘
  - `OpenRepository` — 在浏览器中打开 URL
  - `SetWindowPinned` — 固定窗口（空操作，前端控制）
- **拖拽机制**：通过 CSS 属性 `--wails-draggable: drag` 实现，前端根据 `isPinned` 状态动态切换
- **数据持久化**：任务数据和设置存储在 localStorage（键名 `tasks` / `themeColor` / `isDarkMode` / `windowLevel`）
- **数据导入导出**：导出为 JSON（含任务 + 设置 + 版本号），导入时合并设置
- **主题系统**：6 种主题色 + 浅色/深色模式，通过 CSS 变量 `--theme-color` 实现
- **Task 接口**：`{ id, text, completed, createdAt, completedAt? }`
- **分页**：每页 3 条，支持智能页码省略显示

## 注意事项

- 修改 `app.go` 中的方法后，需执行 `wails generate module` 重新生成前端绑定
- 前端调用 Go 方法通过 `wailsjs/go/main/App` 中的自动生成函数
- 应用禁止了右键菜单和 F12 等开发者工具快捷键
- 当前无系统托盘支持（Wails v2.12.0 暂不内置），关闭按钮隐藏窗口到不可见状态
