package utils

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"mytools/global"

	ffmpeg "github.com/u2takey/ffmpeg-go"
	"github.com/vchimishuk/chub/cue"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

func Wav2Flac(path, outputDir string, info os.FileInfo) error {
	nameWithoutExt := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
	fmt.Println("nameWithoutExt......", nameWithoutExt)

	outputPath := filepath.Join(outputDir, nameWithoutExt+".flac")
	// err := cmd.Run()
	err := ffmpeg.Input(path).Output(outputPath,
		ffmpeg.KwArgs{
			"c:a":               "flac",
			"compression_level": 8,
			// "ar":                44100, // 採樣率
			// "sample_fmt":        "s16", // 16-bit

			// "ar":         48000, // 採樣率
			// "sample_fmt": "s32", // 24-bit
			"ac": 2, // stereo
		}).
		WithErrorOutput(os.Stderr). // 顯示錯誤
		OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
		Run()
	if err != nil {
		return err
	}
	return nil
}

func Flac2Wav(path, outputDir string, info os.FileInfo) error {
	nameWithoutExt := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
	outputPath := filepath.Join(outputDir, nameWithoutExt+".wav")
	err := ffmpeg.Input(path).Output(outputPath,
		ffmpeg.KwArgs{
			"c:a":               "pcm_s16le", // 16-bit PCM（最常見的 WAV 相容格式）
			"compression_level": 8,
		}).
		WithErrorOutput(os.Stderr). // 顯示錯誤
		OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
		Run()
	if err != nil {
		return err
	}
	return nil
}

func Ape2Flac(path, outputDir string, info os.FileInfo) error {
	nameWithoutExt := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
	outputPath := filepath.Join(outputDir, nameWithoutExt+".flac")
	err := ffmpeg.Input(path).Output(outputPath,
		ffmpeg.KwArgs{
			"c:a":               "flac",
			"compression_level": 8,
		}).
		WithErrorOutput(os.Stderr). // 顯示錯誤
		OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
		Run()
	if err != nil {
		return err
	}
	return nil
}

func Ape2Wav(path, outputDir string, info os.FileInfo) error {
	nameWithoutExt := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
	outputPath := filepath.Join(outputDir, nameWithoutExt+".wav")
	// err := cmd.Run()
	err := ffmpeg.Input(path).Output(outputPath,
		ffmpeg.KwArgs{
			"c:a":          "pcm_s16le",
			"map_metadata": 0,
			"map_chapters": 0, // 採樣率
		}).
		WithErrorOutput(os.Stderr).SetFfmpegPath(global.FFmpegPath). // 顯示錯誤
		Run()
	if err != nil {
		return err
	}
	return nil
}

func DivWav2FlacByCue(cueFile, audioFile, ext string) error {
	sheet, err := cue.ParseFile(cueFile)
	if err != nil {
		Logger.Errorf("解析 CUE 失败: %v", err)
		return err
	}
	album := sheet.Title
	artist := sheet.Performer
	fileDir := filepath.Dir(audioFile)
	file := sheet.Files[0]
	for i, t := range file.Tracks {
		trackNum := i + 1
		title := t.Title

		start := indexToSeconds(t.Indexes[0])
		var duration float64

		if i < len(file.Tracks)-1 {
			nextStart := indexToSeconds(file.Tracks[i+1].Indexes[0])
			duration = nextStart - start
		} else {
			duration = 0
		}
		output := ""

		if t.Performer != "" {
			output = fmt.Sprintf("%s/%s - %s%s", fileDir, t.Performer, t.Title, ext)
		} else {
			output = fmt.Sprintf("%s/%s%s", fileDir, t.Title, ext)
		}
		extName := ""
		switch ext {
		case ".flac":
			extName = FalcExt
		case ".wav":
			extName = WavExt
		}

		args := ffmpeg.KwArgs{
			"c:a":               extName,
			"compression_level": 8,
			"ar":                44100, // 採樣率
			"sample_fmt":        "s16", // 16-bit
			"ac":                2,     // stereo
			"metadata": []string{
				fmt.Sprintf("title=%s", title),
				fmt.Sprintf("artist=%s", t.Performer),
				fmt.Sprintf("album=%s", album),
				fmt.Sprintf("album_artist=%s", artist),
				fmt.Sprintf("track=%d", trackNum),
			},
		}
		if duration > 0 {
			args["t"] = fmt.Sprintf("%.3f", duration)
		}

		err = ffmpeg.Input(audioFile,
			ffmpeg.KwArgs{"ss": fmt.Sprintf("%.3f", start)}, // 开始时间
		).Output(output, args, ffmpeg.KwArgs{}).OverWriteOutput().SetFfmpegPath(global.FFmpegPath).Run()

		//ffmpeg -ss 1970.293 -i 群星.-.[30金曲珍藏VOL.4 送行&阿郎 CD1](2009)[WAV].wav -ac 2 -ar 44100 -c:a flac -compression_level 8
		// -metadata title=月光河 -metadata artist=豪记大对唱 -metadata album=30金曲珍藏VOL.4 -metadata album_artist=群星  豪记大对唱 - 月光河.flac -y
		//-----------------------------------------------------
		// 示例：运行 FFmpeg 命令（替换为你实际的参数）
		// args := []string{}
		// if duration > 0 {
		// 	args = append(args, "-t")
		// 	args = append(args, fmt.Sprintf("%.3f", duration))
		// }

		// args = append(args,
		// 	"-i", audioFile,
		// 	"-ss", fmt.Sprintf("%.3f", start),
		// 	"-c:a", extName,
		// 	"-compression_level", "8",
		// 	"-ar", "44100",
		// 	"-sample_fmt", "s16",
		// 	"-ac", "2",
		// 	"-metadata", fmt.Sprintf("title=%s", title),
		// 	"-metadata", fmt.Sprintf("artist=%s", t.Performer),
		// 	"-metadata", fmt.Sprintf("album=%s", album),
		// 	"-metadata", fmt.Sprintf("album_artist=%s", artist),
		// 	"-metadata", fmt.Sprintf("track=%d", trackNum),
		// 	output,
		// 	"-y",
		// )

		// cmd := exec.Command(global.FFmpegPath, args...)
		// cmdStr := cmd.String()
		// Logger.Debug("cmdStr.............", cmdStr)
		// cmd.Stdout = os.Stdout
		// cmd.Stderr = os.Stderr

		// Logger.Infof("Running FFmpeg from: %s\n", global.FFmpegPath)
		// if err := cmd.Run(); err != nil {
		// 	Logger.Errorf("FFmpeg execution failed: %v\n", err)
		// 	continue
		// }
		//-----------------------------------------------------

		if err != nil {
			Logger.Errorf("分割 Track %d 失败: %v", trackNum, err)
			continue
		}
		fmt.Printf("已生成: %s (从 %.2fs 到 %.2fs)\n", output, start, duration)
	}
	return nil
}
func indexToSeconds(idx *cue.Index) float64 {
	return float64(idx.Time.Min*60+idx.Time.Sec) + float64(idx.Time.Frames)/75.0
}

// 通过cue文件分割wav到flac
func DivWav2Flac(dir, ext string) error {
	Logger.Infof("開始掃描目錄: %s\n\n", dir)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.EqualFold(filepath.Ext(path), ".cue") {
			return nil
		}
		cuePath := path
		err = CheckUtf8(cuePath) // 確保 cue 檔是 UTF-8 編碼，否則後續解析可能出問題
		if err != nil {
			Logger.Errorf("跳過 %s：無法轉換為 UTF-8 (%v)\n", cuePath, err)
			return nil
		}

		dir := filepath.Dir(cuePath)

		// === 從 cue 檔內解析 FILE "xxx.wav" ===
		wavName, err := extractWavFromCue(cuePath)
		if err != nil {
			Logger.Errorf("跳過 %s：無法從 cue 讀取 wav 檔名 (%v)\n", cuePath, err)
			return nil
		}

		wavPath := filepath.Join(dir, wavName)
		if _, err := os.Stat(wavPath); os.IsNotExist(err) {
			Logger.Errorf("跳過 %s：找不到 wav 檔 %s\n", cuePath, wavPath)
			return nil
		}

		fmt.Printf("找到配對：\n  cue: %s\n  wav: %s\n", cuePath, wavPath)

		err = DivWav2FlacByCue(cuePath, wavPath, ext)

		// 切換到該目錄執行（*.flac 會產生在這裡）
		// cmdStr := fmt.Sprintf(
		// 	`shnsplit -f %q -t "%%n.%%p - %%t" -o flac %q && cuetag %q *.flac`,
		// 	filepath.Base(cuePath),
		// 	wavName, // 這裡直接用 cue 內讀出的 wav 檔名
		// 	filepath.Base(cuePath),
		// )

		// fmt.Printf("執行命令：在 %s 目錄下運行：\n  %s\n", dir, cmdStr)

		// cmd := exec.Command("sh", "-c", cmdStr)
		// cmd.Dir = dir

		// output, err := cmd.CombinedOutput()
		if err != nil {
			Logger.Errorf("執行失敗 (%s)：\n錯誤：%v\n輸出：\n", cuePath, err)
		} else {
			Logger.Infof("成功處理 %s\n輸出：\n", cuePath)
		}

		fmt.Println("----------------------------------------")
		return nil
	})

	if err != nil {
		Logger.Fatalf("掃描失敗：%v", err)
	}
	Logger.Info("全部處理完成！")
	return nil
}

// 從 cue 檔讀取 FILE "xxx.wav" 這一行（支援有無引號、空格）
func extractWavFromCue(cuePath string) (string, error) {
	data, err := os.ReadFile(cuePath)
	if err != nil {
		return "", err
	}

	// 正則：匹配 FILE "檔名" 或 FILE 檔名
	re := regexp.MustCompile(`(?i)FILE\s+["']?([^"'\r\n]+)["']?`)
	matches := re.FindStringSubmatch(string(data))
	if len(matches) < 2 {
		return "", fmt.Errorf("找不到 FILE 行")
	}

	wavName := strings.TrimSpace(matches[1])
	// 有些 cue 會寫完整路徑，只取檔名
	return filepath.Base(wavName), nil
}

// ConvertToUTF8 把 []byte 从指定编码转成 UTF-8 string
func ConvertToUTF8(raw []byte, encName string) ([]byte, error) {
	enc, err := GetDecoder(encName)
	if err != nil {
		Logger.Errorf("获取编码失败: %v", err)
		return nil, err
	}

	reader := transform.NewReader(bytes.NewReader(raw), enc.NewDecoder())
	utf8Bytes, err := io.ReadAll(reader)
	if err != nil {
		Logger.Errorf("转换编码失败: %v", err)
		return nil, err
	}
	return utf8Bytes, nil
}

// EncodingByName 根据常见名称返回 Decoder
func GetDecoder(name string) (encoding.Encoding, error) {
	switch name {
	case "gbk", "gb2312":
		return simplifiedchinese.GBK, nil
	case "gb18030":
		return simplifiedchinese.GB18030, nil
	case "big5":
		return traditionalchinese.Big5, nil
	case "windows-1252", "cp1252":
		return charmap.Windows1252, nil
	case "iso-8859-1":
		return charmap.ISO8859_1, nil
	case "shiftjis":
		return japanese.ShiftJIS, nil
	default:
		return nil, fmt.Errorf("不支持的编码: %s", name)
	}
}

func MergeAudio(outputFileName, ext, inputDir, outputDir string) error {
	Logger.Infof("開始掃描目錄: %s\n\n", inputDir)
	// outputDir := inputDir + "_out"
	EnsureDir([]string{outputDir})
	audioFiles := []string{}
	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.EqualFold(filepath.Ext(path), ext) {
			return nil
		}
		audioFiles = append(audioFiles, path)
		return nil
	})
	if err != nil {
		Logger.Fatalf("掃描失敗：%v", err)
	}
	filePath := fmt.Sprintf("%s/%s%s", outputDir, outputFileName, ext)
	switch ext {
	case ".wav":
		Logger.Info("合并wav")
		mergeWav(audioFiles, filePath)
	case ".flac":
		Logger.Info("合并flac")
		mergeFlac(audioFiles, filePath)
	}

	Logger.Info("全部處理完成！")
	return nil
}

func mergeFlac(audioFiles []string, filePath string) error {
	// 建立臨時的 concat list 檔（ffmpeg-go 沒有直接內建 concat demuxer list，但可以用這個方式繞）
	f, err := os.CreateTemp(os.TempDir(), "wails-concat-list-*.tmp")
	if err != nil {
		fmt.Println("建立 list 檔失敗:", err)
		return err
	}
	listFile := f.Name()
	defer f.Close()
	defer os.Remove(listFile) // 執行完自動刪除

	for _, file := range audioFiles {
		// 建議使用絕對路徑避免問題
		absPath, _ := filepath.Abs(file)
		fmt.Fprintf(f, "file '%s'\n", absPath)
	}

	err = ffmpeg.Input(listFile, ffmpeg.KwArgs{
		"f":    "concat",
		"safe": "0",
	}).Output(filePath, ffmpeg.KwArgs{
		"c:a": "flac", // 或 libmp3lame / aac / copy（若格式允許）
		// "compression_level": "8",    // flac 壓縮等級
		"map_metadata": "0", // 保留第一個檔案的 metadata（如標籤）
	}).OverWriteOutput().SetFfmpegPath(global.FFmpegPath).Run()
	if err != nil {
		fmt.Printf("合併失敗: %v\n", err)
		fmt.Println("常見原因：檔案格式不一致、取樣率不同、聲道數不同")
		return err
	}
	generateCue(filePath, audioFiles)
	fmt.Printf("無損合併完成 → %s\n", filePath)
	return nil
}

func mergeWav(audioFiles []string, filePath string) error {
	// 建立臨時的 concat list 檔（ffmpeg-go 沒有直接內建 concat demuxer list，但可以用這個方式繞）
	f, err := os.CreateTemp(os.TempDir(), "wails-concat-list-*.tmp")
	if err != nil {
		fmt.Println("建立 list 檔失敗:", err)
		return err
	}
	listFile := f.Name()

	defer f.Close()
	defer os.Remove(listFile) // 執行完自動刪除

	for _, file := range audioFiles {
		// 建議使用絕對路徑避免問題
		absPath, _ := filepath.Abs(file)
		fmt.Fprintf(f, "file '%s'\n", absPath)
	}

	err = ffmpeg.Input(listFile, ffmpeg.KwArgs{
		"f":    "concat",
		"safe": "0",
	}).Output(filePath, ffmpeg.KwArgs{
		"c": "copy", // 無損直接串接
		// "compression_level": "8",    // flac 壓縮等級
		// "c:a":               "flac", // 或 libmp3lame / aac / copy（若格式允許）
	}).OverWriteOutput().SetFfmpegPath(global.FFmpegPath).Run()
	if err != nil {
		fmt.Printf("合併失敗: %v\n", err)
		fmt.Println("常見原因：檔案格式不一致、取樣率不同、聲道數不同")
		return err
	}
	generateCue(filePath, audioFiles)
	fmt.Printf("無損合併完成 → %s\n", filePath)
	return nil
}

func generateCue(outputWav string, files []string) error {
	ext := filepath.Ext(outputWav)
	fileName := strings.TrimSuffix(filepath.Base(outputWav), filepath.Ext(outputWav))
	dir := filepath.Dir(outputWav)
	cueFile := dir + "/" + fileName + ".cue"
	f, err := os.OpenFile(
		cueFile,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0644,
	)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintf(f, "PERFORMER \"%s\"\n", "群星") //演唱者
	fmt.Fprintf(f, "TITLE \"%s\"\n", "经典专辑")   //专辑名称
	fmt.Fprintf(f, "FILE \"%s\" WAVE\n", fileName+ext)

	var offset float64
	for i, file := range files {
		// title, artist, dur, err := GetAudioMetadata(file)
		metadata, err := GetAudioMetadata(file)
		if err != nil {
			fmt.Println("GetAudioMetadata....", err)
			return err
		}
		artist := metadata.Format.Tags.Artist
		title := metadata.Format.Tags.Title
		durationStr := metadata.Format.Duration

		dur, err := strconv.ParseFloat(durationStr, 64)
		if err != nil {
			fmt.Println("转换失败:", err)
			return err
		}

		fmt.Fprintf(f, "  TRACK %02d AUDIO\n", i+1)
		fmt.Fprintf(f, "    TITLE \"%s\"\n", title)
		fmt.Fprintf(f, "    PERFORMER \"%s\"\n", artist) //演唱者
		fmt.Fprintf(f, "    INDEX 01 %s\n", secondsToCueTime(offset))

		offset += dur
	}
	return nil
}

func secondsToCueTime(seconds float64) string {
	totalFrames := int(seconds * 75)
	minutes := totalFrames / (75 * 60)
	secondsPart := (totalFrames / 75) % 60
	frames := totalFrames % 75
	return fmt.Sprintf("%02d:%02d:%02d", minutes, secondsPart, frames)
}
