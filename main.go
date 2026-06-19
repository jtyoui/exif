package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/jtyoui/exif/internal/dateformat"
	"github.com/jtyoui/exif/internal/logger"
	"github.com/jtyoui/exif/internal/media"
	"github.com/jtyoui/exif/internal/processor"
	"github.com/jtyoui/exif/internal/settings"
	"github.com/jtyoui/exif/internal/uilog"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	defaultWindowWidth  = 600
	defaultWindowHeight = 700
	minWindowWidth      = 600
	minWindowHeight     = 550
)

type ExifService struct{}

type detectFilenamePatternsResult struct {
	FileCount      int                       `json:"fileCount"`
	Rules          []dateformat.DetectedRule `json:"rules"`
	UnmatchedFiles []dateformat.MatchedFile  `json:"unmatchedFiles"`
}

func (s *ExifService) DetectFilenamePatterns(sourceFolder, scope, customRulesJSON string) (string, error) {
	files, err := media.ListSourceFiles(sourceFolder, scope)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrInvalid) {
			return marshalDetectResult(0, dateformat.DetectResult{})
		}
		return "", fmt.Errorf("读取源文件失败: %w", err)
	}
	if len(files) == 0 {
		return marshalDetectResult(0, dateformat.DetectResult{})
	}

	customRules, err := settings.ParseEnabledCustomRules(customRulesJSON)
	if err != nil {
		return "", fmt.Errorf("解析自定义规则失败: %w", err)
	}

	result, err := dateformat.DetectFromPaths(files, customRules)
	if err != nil {
		return "", fmt.Errorf("识别文件名日期格式失败: %w", err)
	}

	return marshalDetectResult(len(files), result)
}

func marshalDetectResult(fileCount int, result dateformat.DetectResult) (string, error) {
	rules := result.Rules
	if rules == nil {
		rules = []dateformat.DetectedRule{}
	}
	unmatched := result.UnmatchedFiles
	if unmatched == nil {
		unmatched = []dateformat.MatchedFile{}
	}
	payload, err := json.Marshal(detectFilenamePatternsResult{
		FileCount:      fileCount,
		Rules:          rules,
		UnmatchedFiles: unmatched,
	})
	if err != nil {
		return "", fmt.Errorf("序列化识别结果失败: %w", err)
	}
	return string(payload), nil
}

func (s *ExifService) ListSourceFiles(sourceFolder, scope string) (string, error) {
	files, err := media.ListSourceFiles(sourceFolder, scope)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("未找到可扫描的照片或视频文件")
		}
		return "", fmt.Errorf("读取源文件失败: %w", err)
	}

	payload, err := json.Marshal(files)
	if err != nil {
		return "", fmt.Errorf("序列化文件列表失败: %w", err)
	}

	return string(payload), nil
}

func initUILog(app *application.App) {
	uilog.SetEmitter(func(entry uilog.Entry) {
		app.Event.Emit("ui-log", entry)
	})
}

func (s *ExifService) ProcessPhotos(settingsJSON string) (string, error) {
	logger.Info("ProcessPhotos 调用")

	var cfg settings.ProcessSettings
	if err := json.Unmarshal([]byte(settingsJSON), &cfg); err != nil {
		logger.Error("解析设置 JSON 失败: %v", err)
		uilog.Error("设置解析失败：%v", err)
		return "", fmt.Errorf("invalid settings: %w", err)
	}

	summary, err := processor.Process(cfg)
	if err != nil {
		logger.Error("处理失败: %v", err)
		uilog.Error("处理失败：%v", err)
		return "", err
	}

	return processor.FormatSummary(summary), nil
}

func (s *ExifService) Ping() string {
	return "pong"
}

func main() {
	app := application.New(application.Options{
		Name:        "日期修复器",
		Description: "批量读取与修复 EXIF 元数据日期",
		Services: []application.Service{
			application.NewService(&ExifService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "日期修复器",
		Width:            defaultWindowWidth,
		Height:           defaultWindowHeight,
		MinWidth:         minWindowWidth,
		MinHeight:        minWindowHeight,
		BackgroundColour: application.NewRGB(240, 240, 240),
		URL:              "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropLiquidGlass,
			TitleBar:                application.MacTitleBarHiddenInset,
			LiquidGlass: application.MacLiquidGlass{
				CornerRadius: 0,
			},
		},
	})

	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		app.Quit()
	})

	setupApp(app)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func setupApp(app *application.App) {
	initUILog(app)
}
