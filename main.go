package main

import (
	"embed"
	"os"
	"path/filepath"
	"strings"

	"mytools/config"
	"mytools/db"
	"mytools/global"
	"mytools/pkg"
	"mytools/utils"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed bin/**
var binFS embed.FS

func main() {
	utils.InitLog()
	db.AutoMigrate()

	pkg.InitBin(binFS)
	// 可选：程序结束时清理临时目录
	defer os.RemoveAll(filepath.Dir(global.FFmpegPath))
	// 可选：程序结束时清理临时目录
	defer os.RemoveAll(filepath.Dir(global.FFprobePath))

	a := NewApp()

	err := wails.Run(&options.App{
		Title:         config.GetAppDetails().Name,
		Width:         1600,
		Height:        900,
		MinWidth:      1600,
		MinHeight:     900,
		MaxWidth:      1920,
		MaxHeight:     1080,
		DisableResize: false,
		Fullscreen:    false,
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Handler:    nil,
			Middleware: nil,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1}, // Dark theme background
		OnStartup:        a.Startup,
		OnShutdown:       a.Shutdown,
		Bind: []interface{}{
			a,
		},
		LogLevel:           logger.DEBUG,
		LogLevelProduction: logger.DEBUG, // 或 logger.INFO
		CSSDragProperty:    "--wails-draggable",
		CSSDragValue:       "drag",
		Debug: options.Debug{
			OpenInspectorOnStartup: false,
		},
		Mac: &mac.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			About: &mac.AboutInfo{
				Title: config.GetAppDetails().Name + " v" + config.GetAppDetails().Version,
				Message: strings.Join([]string{
					"A powerful desktop application for creating and managing mock HTTP servers.",
					"",
					"Built with Wails, Go, and React.",
					"",
					"© 2025 Tachera Sasi",
				}, "\n"),
				Icon: nil,
			},
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableWindowIcon:                 false,
			DisableFramelessWindowDecorations: false,
			Theme:                             windows.SystemDefault,
		},
		Linux: &linux.Options{
			Icon:                []byte{},
			WindowIsTranslucent: false,
			WebviewGpuPolicy:    linux.WebviewGpuPolicyAlways,
			ProgramName:         config.GetAppDetails().Name,
		},
	})

	if err != nil {
		println("Fatal: Failed to start application:", err.Error())
	}
}
