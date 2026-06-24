package main

import (
	"context"
	_ "embed"
	"runtime"
	"time"

	"github.com/getlantern/systray"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed public/icon.ico
var trayIcon []byte

var (
	trayCtx       context.Context
	trayDoneCh    = make(chan struct{})
	trayActionCh  = make(chan struct{}, 1) // 带缓冲 channel，解耦托盘事件与 Wails runtime 调用
	windowOnTop   int32 = 1               // atomic: 1=置顶, 0=普通。默认与 main.go AlwaysOnTop: true 一致
)

// startTray 在后台 goroutine 中启动系统托盘
// LockOSThread 锁定消息泵 goroutine 到当前 OS 线程，防止 Go 调度器迁移
// 这是 Windows 消息泵正常工作的必要条件（窗口消息队列的线程亲和性）
func startTray(ctx context.Context) {
	runtime.LockOSThread()
	trayCtx = ctx
	systray.Run(onTrayReady, onTrayExit)
}

// stopTray 停止系统托盘（由 Wails OnShutdown 回调）
func stopTray() {
	systray.Quit()
}

// trayHandlerLoop 处理来自托盘图标的窗口切换请求
// 在独立 goroutine 中运行（非 LockOSThread），避免阻塞 Windows 消息泵
func trayHandlerLoop() {
	for {
		select {
		case <-trayActionCh:
			if globalApp != nil {
				// 统一走 ToggleWindow()，确保窗口隐藏状态单一来源
				globalApp.ToggleWindow()
			}
			// 防抖：处理完后 500ms 内不响应新点击，同时可响应退出信号
			select {
			case <-time.After(500 * time.Millisecond):
			case <-trayDoneCh:
				return
			}
		case <-trayDoneCh:
			return
		}
	}
}

func onTrayReady() {
	systray.SetIcon(trayIcon)
	systray.SetTooltip("T0Do - 轻量级任务清单")

	// 双击/左键托盘图标：非阻塞发送信号到 trayActionCh
	// 避免在消息泵线程中直接调用 Wails runtime（可能阻塞消息泵）
	systray.SetOnDClick(func() {
		select {
		case trayActionCh <- struct{}{}:
		default:
		}
	})

	// 启动托盘事件处理循环
	go trayHandlerLoop()

	mSettings := systray.AddMenuItem("设置", "打开设置")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "退出应用")

	go func() {
		for {
			select {
			case <-mSettings.ClickedCh:
				if trayCtx != nil {
					wailsRuntime.Show(trayCtx)
					wailsRuntime.EventsEmit(trayCtx, "toggle-settings")
				}
			case <-mQuit.ClickedCh:
				if trayCtx != nil {
					wailsRuntime.Quit(trayCtx)
				}
			case <-trayDoneCh:
				return
			}
		}
	}()
}

func onTrayExit() {
	close(trayDoneCh)
}
