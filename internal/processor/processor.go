package processor

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jtyoui/exif/internal/dateformat"
	"github.com/jtyoui/exif/internal/exifmeta"
	"github.com/jtyoui/exif/internal/logger"
	"github.com/jtyoui/exif/internal/media"
	"github.com/jtyoui/exif/internal/settings"
	"github.com/jtyoui/exif/internal/uilog"
)

const (
	defaultWorkers = 8
	maxErrorLines  = 20
)

type Summary struct {
	Total     int
	Processed int
	Skipped   int
	Unchanged int
	Failed    int
	Lines     []string
}

func Process(cfg settings.ProcessSettings) (Summary, error) {
	logger.Info("开始处理，源路径=%s，范围=%s，目标=%v", cfg.SourceFolder, cfg.Scope, cfg.DateRecovery.Targets)

	if err := cfg.Validate(); err != nil {
		logger.Error("配置校验失败: %v", err)
		return Summary{}, err
	}

	files, err := media.ListSourceFiles(cfg.SourceFolder, cfg.Scope)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrInvalid) {
			return emptyFilesSummary(), nil
		}
		return Summary{}, fmt.Errorf("读取源文件失败: %w", err)
	}
	if len(files) == 0 {
		return emptyFilesSummary(), nil
	}
	logger.Info("扫描到 %d 个文件", len(files))
	uilog.Info("扫描到 %d 个文件", len(files))

	destRoot := strings.TrimSpace(cfg.DestinationFolder)
	if destRoot != "" {
		if err := os.MkdirAll(destRoot, 0o755); err != nil {
			return Summary{}, fmt.Errorf("无法创建目标文件夹: %w", err)
		}
	}

	writer, err := exifmeta.NewWriter()
	if err != nil {
		logger.Error("初始化写入引擎失败: %v", err)
		return Summary{}, err
	}
	defer writer.Close()
	if writer.ExifToolAvailable() {
		logger.Info("写入引擎: ExifTool + 内置解析器")
	} else {
		logger.Warn("ExifTool 不可用，文件创建时间等部分目标将无法写入（brew install exiftool）")
		logger.Info("写入引擎: 内置解析器")
		uilog.Info("未检测到 ExifTool，部分格式或文件时间字段可能无法修复（可执行 brew install exiftool 安装）")
	}

	ruleGroups := dateformat.RuleGroups{
		Builtin:  cfg.DateRecovery.EnabledRules(cfg.DateRecovery.BuiltinRules),
		Detected: cfg.DateRecovery.EnabledRules(cfg.DateRecovery.DetectedRules),
		Custom:   cfg.DateRecovery.EnabledRules(cfg.DateRecovery.CustomRules),
	}

	var preselected map[string]time.Time
	if cfg.DateRecovery.MatchMode == "selected_only" {
		preselected = cfg.DateRecovery.PreselectedTimes()
	}

	jobs := make([]fileJob, len(files))
	workers := workerCount(len(files))
	logger.Debug("启动 %d 个 worker 解析日期", workers)

	var failed atomic.Int32
	var errLinesMu sync.Mutex
	errLines := make([]string, 0, maxErrorLines)

	var wg sync.WaitGroup
	fileCh := make(chan int, len(files))
	for i := range files {
		fileCh <- i
	}
	close(fileCh)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range fileCh {
				job := resolveJob(files[idx], cfg, ruleGroups, preselected)
				if job.err != nil {
					failed.Add(1)
					logger.Error("解析失败 %s: %v", filepath.Base(files[idx]), job.err)
					uilog.Fail("%s：解析失败，%v", files[idx], job.err)
					appendErrorLine(&errLinesMu, &errLines, files[idx], job.err)
					jobs[idx] = job
					continue
				}
				jobs[idx] = job
			}
		}()
	}
	wg.Wait()

	var processed, skipped, unchanged int
	hasDestination := destRoot != ""
	removedSources := make([]string, 0, len(files))
	for i, job := range jobs {
		if job.err != nil {
			continue
		}
		if job.skipped {
			skipped++
			logger.Debug("跳过 %s: 未匹配日期规则", filepath.Base(files[i]))
			uilog.Skip("%s：未匹配日期规则", files[i])
			continue
		}

		sourcePath := files[i]

		if hasDestination && job.outputPath != sourcePath {
			destPath := job.outputPath
			if cfg.DateRecovery.CorrectExtension {
				var extCorrected bool
				var err error
				destPath, extCorrected, err = exifmeta.CorrectOutputExtension(sourcePath, job.outputPath)
				if err != nil {
					failed.Add(1)
					logger.Error("纠正后缀失败 %s: %v", filepath.Base(sourcePath), err)
					uilog.Fail("%s：纠正后缀失败，%v", sourcePath, err)
					appendErrorLine(&errLinesMu, &errLines, sourcePath, err)
					continue
				}
				if extCorrected {
					logger.Info("纠正目标后缀 %s -> %s", filepath.Base(job.outputPath), filepath.Base(destPath))
					uilog.Success("%s：已纠正后缀为 %s", job.outputPath, strings.TrimPrefix(strings.ToLower(filepath.Ext(destPath)), "."))
				}
			}

			if _, err := os.Stat(destPath); err == nil {
				destNeedsUpdate, err := writer.NeedsUpdate(destPath, cfg.DateRecovery.Targets, job.when)
				if err != nil {
					failed.Add(1)
					logger.Error("读取失败 %s: %v", filepath.Base(destPath), err)
					uilog.Fail("%s：读取元数据失败，%v", destPath, err)
					appendErrorLine(&errLinesMu, &errLines, destPath, err)
					continue
				}
				if !destNeedsUpdate {
					if err := finalizeSourceMove(&removedSources, sourcePath, false); err != nil {
						failed.Add(1)
						uilog.Fail("%s：%v", sourcePath, err)
						appendErrorLine(&errLinesMu, &errLines, sourcePath, err)
						continue
					}
					unchanged++
					logger.Debug("目标已存在 %s: 已是正确时间，已移除源文件", filepath.Base(sourcePath))
					uilog.Skip("%s：目标已存在且时间正确，已移除源文件", sourcePath)
					continue
				}
			}

			movedViaRename, err := stageFileAtDestination(sourcePath, destPath)
			if err != nil {
				failed.Add(1)
				logger.Error("移动失败 %s: %v", filepath.Base(sourcePath), err)
				uilog.Fail("%s：移动失败，%v", sourcePath, err)
				appendErrorLine(&errLinesMu, &errLines, sourcePath, err)
				continue
			}

			destNeedsUpdate, err := writer.NeedsUpdate(destPath, cfg.DateRecovery.Targets, job.when)
			if err != nil {
				failed.Add(1)
				logger.Error("读取失败 %s: %v", filepath.Base(destPath), err)
				uilog.Fail("%s：读取元数据失败，%v", destPath, err)
				appendErrorLine(&errLinesMu, &errLines, destPath, err)
				continue
			}
			if !destNeedsUpdate {
				if err := finalizeSourceMove(&removedSources, sourcePath, movedViaRename); err != nil {
					failed.Add(1)
					uilog.Fail("%s：%v", sourcePath, err)
					appendErrorLine(&errLinesMu, &errLines, sourcePath, err)
					continue
				}
				unchanged++
				logger.Debug("移动 %s: 已是正确时间", filepath.Base(sourcePath))
				uilog.Skip("%s：移动后已是正确时间", sourcePath)
				continue
			}

			logger.Debug("写入 %s，时间=%s，目标=%v", filepath.Base(destPath), job.when.Format(time.RFC3339), cfg.DateRecovery.Targets)
			if err := writer.Apply(destPath, cfg.DateRecovery.Targets, job.when); err != nil {
				failed.Add(1)
				logger.Error("写入失败 %s: %v", filepath.Base(destPath), err)
				uilog.Fail("%s：写入失败，%v", destPath, err)
				appendErrorLine(&errLinesMu, &errLines, destPath, err)
				continue
			}
			if err := finalizeSourceMove(&removedSources, sourcePath, movedViaRename); err != nil {
				failed.Add(1)
				uilog.Fail("%s：%v", sourcePath, err)
				appendErrorLine(&errLinesMu, &errLines, sourcePath, err)
				continue
			}
			processed++
			uilog.Success("%s：已修复日期", destPath)
			continue
		}

		workingPath := sourcePath
		if cfg.DateRecovery.CorrectExtension {
			var extCorrected bool
			var err error
			workingPath, extCorrected, err = exifmeta.AlignPathExtension(sourcePath)
			if err != nil {
				failed.Add(1)
				logger.Error("纠正后缀失败 %s: %v", filepath.Base(sourcePath), err)
				uilog.Fail("%s：纠正后缀失败，%v", sourcePath, err)
				appendErrorLine(&errLinesMu, &errLines, sourcePath, err)
				continue
			}
			if extCorrected {
				logger.Info("纠正后缀 %s -> %s", filepath.Base(sourcePath), filepath.Base(workingPath))
				uilog.Success("%s：已纠正后缀为 %s", sourcePath, strings.TrimPrefix(strings.ToLower(filepath.Ext(workingPath)), "."))
			}
		}

		needsUpdate, err := writer.NeedsUpdate(workingPath, cfg.DateRecovery.Targets, job.when)
		if err != nil {
			failed.Add(1)
			logger.Error("读取失败 %s: %v", filepath.Base(workingPath), err)
			uilog.Fail("%s：读取元数据失败，%v", workingPath, err)
			appendErrorLine(&errLinesMu, &errLines, workingPath, err)
			continue
		}

		if !needsUpdate {
			unchanged++
			logger.Debug("跳过 %s: 已是正确时间", filepath.Base(workingPath))
			uilog.Skip("%s：已是正确时间", workingPath)
			continue
		}

		logger.Debug("写入 %s，时间=%s，目标=%v", filepath.Base(workingPath), job.when.Format(time.RFC3339), cfg.DateRecovery.Targets)
		if err := writer.Apply(workingPath, cfg.DateRecovery.Targets, job.when); err != nil {
			failed.Add(1)
			logger.Error("写入失败 %s: %v", filepath.Base(workingPath), err)
			uilog.Fail("%s：写入失败，%v", workingPath, err)
			appendErrorLine(&errLinesMu, &errLines, workingPath, err)
			continue
		}
		processed++
		uilog.Success("%s：已修复日期", workingPath)
	}

	if hasDestination && len(removedSources) > 0 {
		if err := removeEmptySourceDirs(cfg.SourceFolder, cfg.Scope, removedSources); err != nil {
			logger.Warn("清理空文件夹时出现问题: %v", err)
		}
	}

	logger.Info("处理完成: 共 %d，成功 %d，跳过 %d，已是正确时间 %d，失败 %d", len(files), processed, skipped, unchanged, int(failed.Load()))

	skipTotal := skipped + unchanged
	uilog.Info("处理完成：共 %d 个文件，成功 %d，失败 %d，跳过 %d", len(files), processed, int(failed.Load()), skipTotal)

	summary := Summary{
		Total:     len(files),
		Processed: processed,
		Skipped:   skipped,
		Unchanged: unchanged,
		Failed:    int(failed.Load()),
		Lines:     buildSummaryLines(summaryCounts{len(files), processed, skipped, unchanged, int(failed.Load())}, errLines, writer.ExifToolAvailable()),
	}
	return summary, nil
}

type summaryCounts struct {
	total, processed, skipped, unchanged, failed int
}

type fileJob struct {
	outputPath string
	when       time.Time
	skipped    bool
	err        error
}

func resolveJob(sourcePath string, cfg settings.ProcessSettings, groups dateformat.RuleGroups, preselected map[string]time.Time) fileJob {
	var when time.Time
	var matched bool

	if cfg.DateRecovery.MatchMode == "selected_only" {
		when, matched = preselected[sourcePath]
	} else {
		when, _, matched = dateformat.ResolveDate(sourcePath, cfg.DateRecovery.MatchMode, groups)
	}
	if !matched {
		switch cfg.DateRecovery.UnmatchedStrategy {
		case "use_file_mtime":
			info, err := os.Stat(sourcePath)
			if err != nil {
				return fileJob{err: err}
			}
			when = info.ModTime()
		default:
			return fileJob{skipped: true}
		}
	}

	outputPath, err := resolveOutputPath(cfg, sourcePath)
	if err != nil {
		return fileJob{err: err}
	}

	return fileJob{outputPath: outputPath, when: when}
}

func resolveOutputPath(cfg settings.ProcessSettings, sourcePath string) (string, error) {
	destRoot := strings.TrimSpace(cfg.DestinationFolder)
	if destRoot == "" {
		return sourcePath, nil
	}

	var rel string
	if cfg.Scope == "all" {
		var err error
		rel, err = filepath.Rel(cfg.SourceFolder, sourcePath)
		if err != nil {
			rel = filepath.Base(sourcePath)
		}
	} else {
		rel = filepath.Base(sourcePath)
	}

	outputPath := filepath.Join(destRoot, rel)
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return "", err
	}
	return outputPath, nil
}

// stageFileAtDestination 将源文件放到目标路径，成功前不删除源文件。
// 目标不存在时优先 os.Rename；跨盘或目标已存在时复制。返回 true 表示已通过重命名完成移动。
func stageFileAtDestination(source, dest string) (renamed bool, err error) {
	if _, statErr := os.Stat(dest); os.IsNotExist(statErr) {
		if renameErr := os.Rename(source, dest); renameErr == nil {
			logger.Debug("移动 %s -> %s", filepath.Base(source), filepath.Base(dest))
			return true, nil
		} else {
			logger.Debug("重命名失败 %s，改用复制: %v", filepath.Base(source), renameErr)
		}
	}

	logger.Debug("复制 %s -> %s", filepath.Base(source), filepath.Base(dest))
	if err := copyFile(source, dest); err != nil {
		return false, err
	}
	return false, nil
}

func removeSourceAfterMove(source string) error {
	logger.Debug("删除源文件 %s（移动完成）", filepath.Base(source))
	if err := os.Remove(source); err != nil {
		logger.Error("删除源文件失败 %s: %v", filepath.Base(source), err)
		return fmt.Errorf("移动后删除源文件 %s 失败: %w", filepath.Base(source), err)
	}
	return nil
}

func copyFile(source, dest string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dst, src); err != nil {
		if closeErr := dst.Close(); closeErr != nil {
			logger.Error("关闭未完成目标文件失败 %s: %v", filepath.Base(dest), closeErr)
		}
		if removeErr := os.Remove(dest); removeErr != nil {
			logger.Error("清理未完成目标文件失败 %s: %v", filepath.Base(dest), removeErr)
		}
		return err
	}
	if err := dst.Close(); err != nil {
		if removeErr := os.Remove(dest); removeErr != nil {
			logger.Error("清理未完成目标文件失败 %s: %v", filepath.Base(dest), removeErr)
		}
		return err
	}

	srcInfo, err := os.Stat(source)
	if err != nil {
		return nil
	}
	return os.Chmod(dest, srcInfo.Mode())
}

func workerCount(total int) int {
	workers := runtime.NumCPU()
	if workers > defaultWorkers {
		workers = defaultWorkers
	}
	if total < workers {
		workers = total
	}
	if workers < 1 {
		workers = 1
	}
	return workers
}

func appendErrorLine(mu *sync.Mutex, lines *[]string, path string, err error) {
	mu.Lock()
	defer mu.Unlock()
	if len(*lines) >= maxErrorLines {
		return
	}
	*lines = append(*lines, fmt.Sprintf("  - %s: %v", path, err))
}

func emptyFilesSummary() Summary {
	logger.Info("未找到可处理的照片或视频文件")
	uilog.Info("未找到可处理的照片或视频文件")
	return Summary{
		Lines: []string{"未找到可处理的照片或视频文件"},
	}
}

func buildSummaryLines(counts summaryCounts, errLines []string, exifTool bool) []string {
	engine := "内置解析器"
	if exifTool {
		engine = "ExifTool + 内置解析器"
	}
	logger.Info("写入引擎：%s", engine)

	skipTotal := counts.skipped + counts.unchanged
	lines := []string{
		fmt.Sprintf("共 %d 个文件，成功 %d，失败 %d，跳过 %d", counts.total, counts.processed, counts.failed, skipTotal),
	}
	if len(errLines) > 0 {
		lines = append(lines, "失败详情（最多 20 条）：")
		lines = append(lines, errLines...)
	}
	return lines
}

func FormatSummary(summary Summary) string {
	var b strings.Builder
	for i, line := range summary.Lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	return b.String()
}
