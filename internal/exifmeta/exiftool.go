package exifmeta

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"github.com/jtyoui/exif/internal/logger"
)

type ExifToolSession struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	mu     sync.Mutex
}

func NewExifToolSession() (*ExifToolSession, error) {
	path, err := exec.LookPath("exiftool")
	if err != nil {
		logger.Debug("PATH 中未找到 exiftool: %v", err)
		return nil, err
	}
	logger.Debug("找到 exiftool: %s", path)

	cmd := exec.Command(path, "-stay_open", "True", "-@", "-")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		logger.Error("启动 exiftool 失败: %v", err)
		return nil, err
	}

	go drainExifToolStderr(stderrPipe)

	session := &ExifToolSession{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewReader(stdoutPipe),
	}

	// ExifTool only emits {ready} after a command finishes (-execute), not on startup.
	if _, err := session.stdin.Write([]byte("-ver\n-execute\n")); err != nil {
		session.Close()
		return nil, fmt.Errorf("exiftool 初始化失败: %w", err)
	}
	if err := session.waitReady(); err != nil {
		session.Close()
		return nil, err
	}
	return session, nil
}

func drainExifToolStderr(r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		logger.Debug("exiftool: %s", line)
	}
	if err := scanner.Err(); err != nil {
		logger.Debug("读取 exiftool stderr 结束: %v", err)
	}
}

func (s *ExifToolSession) ReadTags(path string, tags []string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(tags) == 0 {
		return map[string]string{}, nil
	}

	var buf bytes.Buffer
	for _, tag := range tags {
		fmt.Fprintf(&buf, "-%s\n", tag)
	}
	fmt.Fprintf(&buf, "-s3\n-f\n%s\n-execute\n", path)

	if _, err := s.stdin.Write(buf.Bytes()); err != nil {
		return nil, fmt.Errorf("exiftool 读取失败: %w", err)
	}

	values := make([]string, 0, len(tags))
	for {
		line, err := s.stdout.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("exiftool 响应异常: %w", err)
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "{ready}" {
			break
		}
		if trimmed == "" {
			continue
		}
		values = append(values, trimmed)
	}

	if len(values) != len(tags) {
		return nil, fmt.Errorf("exiftool 返回 %d 个值，期望 %d", len(values), len(tags))
	}

	result := make(map[string]string, len(tags))
	for i, tag := range tags {
		result[tag] = values[i]
	}
	return result, nil
}

func (s *ExifToolSession) WriteTags(path string, tags map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var buf bytes.Buffer
	for tag, value := range tags {
		fmt.Fprintf(&buf, "-%s=%s\n", tag, value)
	}
	fmt.Fprintf(&buf, "-overwrite_original\n-P\n%s\n-execute\n", path)

	logger.Debug("exiftool 写入 %s，标签 %v", path, tags)
	if _, err := s.stdin.Write(buf.Bytes()); err != nil {
		logger.Error("exiftool 写入失败 %s: %v", path, err)
		return fmt.Errorf("exiftool 写入失败: %w", err)
	}
	if err := s.waitReady(); err != nil {
		logger.Error("exiftool 响应异常 %s: %v", path, err)
		return err
	}
	return nil
}

func (s *ExifToolSession) waitReady() error {
	for {
		line, err := s.stdout.ReadString('\n')
		if err != nil {
			return fmt.Errorf("exiftool 响应异常: %w", err)
		}
		if strings.TrimSpace(line) == "{ready}" {
			return nil
		}
	}
}

func (s *ExifToolSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stdin != nil {
		_, _ = s.stdin.Write([]byte("-stay_open\nFalse\n-execute\n"))
		_ = s.stdin.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Wait()
	}
}
