package pkg

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// getFFprobeBinName 根据当前平台返回嵌入的 FFprobe 文件名
func getFFprobeBinName() (string, error) {
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	switch goos {
	case "darwin": // macOS
		switch goarch {
		case "amd64":
			return "bin/ffprobe/ffprobe-darwin-amd64", nil
		case "arm64":
			return "bin/ffprobe/ffprobe-darwin-arm64", nil
		default:
			return "", fmt.Errorf("unsupported macOS arch: %s", goarch)
		}
	case "linux":
		switch goarch {
		case "amd64":
			return "bin/ffprobe/ffprobe-linux-amd64", nil
		case "arm64":
			return "bin/ffprobe/ffprobe-linux-arm64", nil
		default:
			return "", fmt.Errorf("unsupported Linux arch: %s", goarch)
		}
	case "windows":
		switch goarch {
		case "amd64":
			return "bin/ffprobe/ffprobe-windows-amd64.exe", nil
		default:
			return "", fmt.Errorf("unsupported Windows arch: %s", goarch)
		}
	default:
		return "", fmt.Errorf("unsupported OS: %s", goos)
	}
}

// extractFFprobe 从 embed.FS 中提取 FFprobe 二进制到临时目录，并返回其路径
func ExtractFFprobe(binFS fs.FS) (string, error) {
	binName, err := getFFprobeBinName()
	if err != nil {
		return "", err
	}

	// 读取嵌入的文件内容
	binData, err := fs.ReadFile(binFS, binName)
	if err != nil {
		return "", fmt.Errorf("failed to read embedded FFprobe: %w", err)
	}

	// 创建临时目录
	tmpDir, err := os.MkdirTemp("", "ffprobe-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	// 确定二进制文件名（Windows 有 .exe 后缀，其他没有）
	binFileName := "ffprobe"
	if runtime.GOOS == "windows" {
		binFileName += ".exe"
	}
	binPath := filepath.Join(tmpDir, binFileName)

	// 写入文件并设置执行权限
	if err := os.WriteFile(binPath, binData, 0755); err != nil {
		os.RemoveAll(tmpDir) // 清理
		return "", fmt.Errorf("failed to write FFprobe binary: %w", err)
	}

	return binPath, nil
}
