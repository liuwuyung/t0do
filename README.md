# T0Do

<div align="center">
  <img src="public/icon.svg" alt="T0Do Logo" width="120" height="120">
  
  **轻量级桌面任务清单应用**
  
  [![Version](https://img.shields.io/badge/version-0.2.0-blue.svg)]()
  [![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
  [![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://go.dev/)
  [![Wails](https://img.shields.io/badge/Wails-v2-FF3E00.svg)](https://wails.io/)
</div>

## ✨ 特性

- 🎯 **极简设计** - 专注于任务管理的核心功能
- 🚀 **高性能** - 基于 Wails v2 构建，原生性能体验
- 🌙 **深色模式** - 支持浅色/深色主题切换
- 🎨 **主题定制** - 多种主题色彩选择
- 📌 **窗口置顶** - 始终保持在最前端，不错过任何任务
- 🔒 **窗口固定** - 防止意外拖拽，专注工作
- 📊 **任务统计** - 实时显示任务完成情况
- 💾 **数据导入导出** - 支持任务数据的备份和迁移

## 🖼️ 预览

<div align="center">
  <img src="docs/preview.png" alt="T0Do Preview" width="400">
</div>

<div align="center">
  <img src="docs/preview2.png" alt="T0Do Preview" width="400">
</div>

## 🚀 快速开始

### 系统要求

- ✅ Windows 10/11
- ✅ Linux (Ubuntu 22.04+)
- ❌ macOS (暂不支持)

### 安装

#### 从 Releases 下载

1. 访问 [Releases 页面](https://github.com/ataoyan/T-DoList/releases)
2. 下载适合您系统的安装包
3. 运行安装程序

#### 从源码构建

```bash
# 克隆仓库
git clone https://github.com/xxxxx/T0Do.git
cd T0Do

# 安装前端依赖
npm install

# 构建 Windows 可执行文件
build -ldflags="-s -w" -trimpath -tags webkit2_41 -platform windows/amd64

# 构建 Linux 可执行文件（Ubuntu 22.04+ 需安装 webkit2gtk）
# sudo apt install libwebkit2gtk-4.1-dev
wails build -tags webkit2_41 -platform linux/amd64
```

构建产物位于 `build/bin/` 目录下。

## 📖 使用指南

### 基本操作

- **添加任务**: 在输入框中输入任务内容，按回车或点击加号按钮
- **完成任务**: 点击任务前的复选框
- **删除任务**: 点击任务右侧的删除按钮
- **查看详情**: 点击任务文本查看完整内容

### 高级功能

- **窗口置顶**: 在设置中开启"置于顶层"
- **窗口固定**: 在设置中开启"窗口固定"，防止意外拖拽
- **主题切换**: 在设置中选择喜欢的主题色和外观模式
- **数据管理**: 使用导入/导出功能备份和迁移任务数据

## 🛠️ 技术栈

- **前端**: Vue 3 + TypeScript + Vite
- **桌面端**: Wails v2 (Go)
- **系统托盘**: getlantern/systray
- **样式**: CSS3 + CSS Variables
- **存储**: localStorage

## 📁 项目结构

```
T0Do/
├── src/                    # 前端源码
│   ├── App.vue            # 主应用组件
│   ├── main.ts            # 应用入口
│   └── utils/             # 工具函数
├── public/                # 静态资源（图标等）
├── build/                 # Wails 构建配置和产物
├── main.go                # Wails 应用入口
├── app.go                 # Go 绑定方法
├── systray.go             # 系统托盘实现
├── wails.json            # Wails 项目配置
├── package.json          # Node.js 依赖
└── README.md             # 项目说明
```

## 🔧 开发

### 环境准备

```bash
# 安装 Node.js (推荐 18+)
# 安装 Go (推荐 1.21+)
# 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Linux 额外依赖（Ubuntu 22.04+）
sudo apt install libwebkit2gtk-4.1-dev
```

### 开发命令

```bash
# 启动前端开发服务器（独立开发）
npm run dev

# 启动 Wails 桌面开发模式
/home/ubuntu/lzq/gopath/bin/wails dev

# 构建 Windows 可执行文件
wails build -ldflags="-s -w" -trimpath -tags webkit2_41 -platform windows/amd64

# 构建 Linux 可执行文件
wails build -ldflags="-s -w" -trimpath -tags webkit2_41 -platform linux/amd64

# 构建当前平台
wails build
```

## 📝 更新日志

### v0.2.0 (2025-01-XX)

- 🐛 **修复** 任务数量过多时分页按钮超出页面的问题
- 🎨 **优化** 完成任务后不再自动切换到已完成页面，提供更流畅的操作体验

### v0.1.0 (2025-10-25)

- ✨ 初始版本发布
- 🎯 基础任务管理功能
- 🌙 深色模式支持
- 🎨 主题色彩定制
- 📌 窗口置顶功能
- 🔒 窗口固定功能
- 💾 数据导入导出
- 🎉 完成庆祝动画

## 📄 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。

## 👨‍💻 作者

**ATao** - [@ataoyan](https://github.com/ataoyan)

---

<div align="center">
  <p>如果这个项目对您有帮助，请给它一个 ⭐️</p>
  <p>Made with ❤️ by ATao</p>
</div>
# t0do
