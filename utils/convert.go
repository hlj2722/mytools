package utils

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func IsTextFile(ext string) bool {
	supported := map[string]bool{
		".cue": true,
		".txt": true,
		".srt": true,
	}
	return supported[ext]
}

func Gbk2Utf8(dir string) error {
	Logger.Infof("開始掃描目錄: %s\n\n", dir)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !IsTextFile(ext) {
			return nil
		}

		cuePath := path
		err = CheckUtf8(cuePath) // 確保 cue 檔是 UTF-8 編碼，否則後續解析可能出問題
		if err != nil {
			Logger.Errorf("跳過 %s：無法轉換為 UTF-8 (%v)\n", cuePath, err)
			return nil
		}
		return nil
	})

	if err != nil {
		Logger.Errorf("掃描失敗：%v", err)
		return err
	}
	Logger.Info("全部處理完成！")
	return nil
}

func ReadGBKFileToUTF8String(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// 用 transform.NewReader 包裝，邊讀邊轉碼
	reader := transform.NewReader(f, simplifiedchinese.GBK.NewDecoder())

	// 讀取全部內容
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
