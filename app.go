package main

import (
	"context"
	"encoding/json"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// 包级变量，跨 goroutine 共享
var (
	globalApp *App          // 供托盘 handler goroutine 访问 App 实例
	savedWinX int           // 隐藏前保存的窗口 X 坐标
	savedWinY int           // 隐藏前保存的窗口 Y 坐标
	winPosMu  sync.Mutex    // 保护 savedWinX/savedWinY 跨 goroutine 访问
)

type App struct {
	ctx    context.Context
	mu     sync.Mutex // 保护 hidden 字段跨 goroutine 并发访问
	hidden bool
}

func NewApp() *App {
	a := &App{}
	globalApp = a
	return a
}

func (a *App) Start(ctx context.Context) {
	a.ctx = ctx

	// 初始化数据库，启动时自动创建表
	if err := initDB(); err != nil {
		println("数据库初始化失败:", err.Error())
		return
	}

	// 窗口层级由前端通过 GetAllSettings 加载后按需调用 SetWindowAlwaysOnTop / SetWindowNormalLevel
	// main.go 中 AlwaysOnTop: true 作为默认值，避免此处重复设置

	// 在后台启动系统托盘
	go startTray(ctx)
}

// GetTasks 获取所有任务
func (a *App) GetTasks() []Task {
	tasks, err := getTasks()
	if err != nil {
		return nil
	}
	return tasks
}

// AddTask 添加新任务
func (a *App) AddTask(text string, priority int, dueDate string) Task {
	task, err := addTask(text, priority, dueDate)
	if err != nil {
		return Task{}
	}
	return task
}

// UpdateTask 更新任务（文本、优先级、截止时间）
func (a *App) UpdateTask(id string, text string, priority int, dueDate string) Task {
	task, err := updateTask(id, text, priority, dueDate)
	if err != nil {
		return Task{}
	}
	return task
}

// CompleteTask 标记任务为已完成
func (a *App) CompleteTask(id string) Task {
	task, err := completeTask(id)
	if err != nil {
		return Task{}
	}
	return task
}

// UncompleteTask 取消任务完成状态
func (a *App) UncompleteTask(id string) Task {
	task, err := uncompleteTask(id)
	if err != nil {
		return Task{}
	}
	return task
}

// DeleteTask 删除任务
func (a *App) DeleteTask(id string) bool {
	err := deleteTask(id)
	return err == nil
}

// GetSetting 获取设置项
func (a *App) GetSetting(key string) string {
	val, err := getSetting(key)
	if err != nil {
		return ""
	}
	return val
}

// SetSetting 保存设置项
func (a *App) SetSetting(key string, value string) {
	setSetting(key, value)
}

// GetAllSettings 获取所有设置
func (a *App) GetAllSettings() map[string]string {
	settings, err := getAllSettings()
	if err != nil {
		return nil
	}
	return settings
}

// GetAllData 一次性获取全部数据（任务 + 设置），减少前端 IPC 调用
func (a *App) GetAllData() AllData {
	return getAllData()
}

// ImportTasks 批量导入任务（localStorage 迁移用）
func (a *App) ImportTasks(tasksJSON string) bool {
	var tasks []Task
	if err := json.Unmarshal([]byte(tasksJSON), &tasks); err != nil {
		return false
	}
	return importTasks(tasks) == nil
}

// SaveAllSettings 批量保存设置（localStorage 迁移用）
func (a *App) SaveAllSettings(settingsJSON string) bool {
	var settings map[string]string
	if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil {
		return false
	}
	return saveAllSettings(settings) == nil
}

// SetWindowAlwaysOnTop 设置窗口置顶
func (a *App) SetWindowAlwaysOnTop() {
	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
	atomic.StoreInt32(&windowOnTop, 1) // atomic 存储，供其他 goroutine 安全读取
}

// SetWindowNormalLevel 取消窗口置顶，恢复正常层级
func (a *App) SetWindowNormalLevel() {
	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, false)
	atomic.StoreInt32(&windowOnTop, 0) // atomic 存储
}

// ToggleExpanded 切换窗口展开/收缩状态
func (a *App) ToggleExpanded(expanded bool) {
	if expanded {
		wailsRuntime.WindowSetSize(a.ctx, 400, 570)
	} else {
		wailsRuntime.WindowSetSize(a.ctx, 400, 56)
	}
}

// ToggleWindow 切换窗口显示/隐藏（前端 Wails 绑定入口，委托给 toggleWindow）
func (a *App) ToggleWindow() {
	a.toggleWindow()
}

// toggleWindow 窗口显示/隐藏切换的唯一真实来源
// 可从 Wails 绑定 goroutine 和托盘 handler goroutine 安全调用
// 通过 sync.Mutex 保护 hidden 字段，winPosMu 保护窗口位置，atomic 访问 windowOnTop
func (a *App) toggleWindow() {
	a.mu.Lock()
	hidden := a.hidden
	a.hidden = !hidden
	a.mu.Unlock()

	if hidden {
		// 从隐藏到显示：恢复位置 → Show → 恢复置顶
		winPosMu.Lock()
		x, y := savedWinX, savedWinY
		winPosMu.Unlock()
		wailsRuntime.WindowSetPosition(a.ctx, x, y)
		wailsRuntime.Show(a.ctx)
		if atomic.LoadInt32(&windowOnTop) == 1 {
			wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
		}
	} else {
		// 从显示到隐藏：保存位置 → Hide
		x, y := wailsRuntime.WindowGetPosition(a.ctx)
		winPosMu.Lock()
		savedWinX, savedWinY = x, y
		winPosMu.Unlock()
		wailsRuntime.Hide(a.ctx)
	}
}

// OpenRepository 在系统浏览器中打开指定 URL
func (a *App) OpenRepository(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}
	exec.Command(cmd, args...).Start()
}

// SetWindowPinned 固定/取消固定窗口（空操作，前端控制）
func (a *App) SetWindowPinned(pinned bool) {
}
