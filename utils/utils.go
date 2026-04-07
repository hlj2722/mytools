package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ChimeraCoder/gojson"
	"github.com/chromedp/chromedp"
	"github.com/liuzl/gocc"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func IsPortInUse(port int) bool {
	address := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return true // Port is in use
	}
	defer ln.Close()
	return false // Port is available
}

// 通过文件名修改 flac 元数据，文件名格式：歌手 - 歌曲.flac
// func ModifyFlacTagsByFilename(path, artist, songName string) error {
// 	Logger.Debugf("请求url: %s", path)
// 	err := WriteFlacTitleAndArtist(path, artist, songName)
// 	if err != nil {
// 		Logger.Errorf("修改失败 %s: %v", path, err)
// 		return err
// 	}
// 	return nil
// }

func IsContain(a, b string) bool {
	if strings.Contains(a, b) || strings.Contains(b, a) {
		return true
	}
	return false
}

func T2S(input string) (string, error) {
	// 创建转换器：t2s = 繁体 → 简体（大陆标准）
	// 其他选项：
	//   "s2t"   简 → 繁（大陆 → 台湾/香港通用）
	//   "s2tw"  简 → 繁（台湾标准）
	//   "tw2s"  繁（台湾）→ 简（大陆常用词）
	//   "t2tw"  繁 → 繁（台湾标准）
	//   "s2hk"  简 → 繁（香港标准）
	conv, err := gocc.New("t2s")
	if err != nil {
		log.Fatalf("创建转换器失败: %v", err)
		return "", err
	}

	// 	input := `香港和臺灣的自然語言處理技術發展迅速，
	// 但大陸的AI應用更為普及。`

	output, err := conv.Convert(input)
	if err != nil {
		log.Fatalf("转换失败: %v", err)
		return "", err
	}
	return output, nil

	// fmt.Println("原繁体：", input)
	// fmt.Println("转简体：", output)
	// 输出示例：
	// 原繁体：香港和臺灣的自然語言處理技術發展迅速，
	// 但大陸的AI應用更為普及。
	// 转简体：香港和台湾的自然语言处理技术发展迅速，
	// 但大陆的AI应用更为普及。
}

func EnsureDir(paths []string) error {
	for _, path := range paths {
		if err := os.MkdirAll(path, 0755); err != nil {
			// MkdirAll 本身会检查是否存在，已存在不会报错
			// 但我们再确认一下是不是真的目录
			if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
				return nil
			}
			return err
		}
	}
	return nil
}

func IsValidUTF8(data []byte) bool {
	return utf8.Valid(data)
}

func CheckUtf8(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		Logger.Errorf("读取文件失败: %v", err)
		return err
	}
	if !IsValidUTF8(raw) {
		Logger.Infof("不是utf8编码：%s", path)
		utf8bytes, err := ConvertToUTF8(raw, "gbk")
		if err != nil {
			Logger.Errorf("转换编码失败: %v", err)
			return err
		}
		err = os.WriteFile(path, utf8bytes, 0644)
		if err != nil {
			Logger.Errorf("写入文件失败: %v", err)
			return err
		}
	}
	return nil
}

func ConvertArtist(artist string) []string {
	arr := []string{}
	if strings.Contains(artist, "&") {
		artistArr1 := strings.Split(artist, "&")
		arr = append(arr, artistArr1...)
	} else if strings.Contains(artist, "、") {
		artistArr2 := strings.Split(artist, "、")
		arr = append(arr, artistArr2...)
	} else if strings.Contains(artist, " ") {
		artistArr2 := strings.Split(artist, " ")
		arr = append(arr, artistArr2...)
	} else if strings.Contains(artist, "_") {
		artistArr2 := strings.Split(artist, "_")
		arr = append(arr, artistArr2...)
	} else if strings.Contains(artist, "/") {
		artistArr2 := strings.Split(artist, "/")
		arr = append(arr, artistArr2...)
	} else {
		arr = append(arr, artist)
	}
	return ArrayToLower(arr)
}

func ArrayToLower(li []string) []string {
	newArr := []string{}
	for _, item := range li {
		newArr = append(newArr, strings.ToLower(item))
	}
	return newArr
}

// LowercaseJSONKeys 把 JSON 字符串中所有 key 转为小写
func LowercaseJSONKeys(input string) (string, error) {
	var data any
	if err := json.Unmarshal([]byte(input), &data); err != nil {
		return "", err
	}

	lowerData := lowercaseKeys(data)

	output, err := json.MarshalIndent(lowerData, "", "  ")
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// lowercaseKeys 递归转换 key 为小写
func lowercaseKeys(v any) any {
	switch val := v.(type) {
	case map[string]any:
		newMap := make(map[string]any, len(val))
		for k, vv := range val {
			newKey := strings.ToLower(k)
			newMap[newKey] = lowercaseKeys(vv)
		}
		return newMap

	case []any:
		newSlice := make([]any, len(val))
		for i, vv := range val {
			newSlice[i] = lowercaseKeys(vv)
		}
		return newSlice

	default:
		return v // 数字、字符串、布尔等不变
	}
}

func FormatStr(str string) (string, error) {
	newStr, err := T2S(strings.ToLower(str))
	if err != nil {
		return "", err
	}
	return newStr, nil
}

func GetRandomString(in int) string {
	str := "0123456789abcdefghijklmnopqrstuvwxyz"
	bytes := []byte(str)
	result := []byte{}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < in; i++ {
		result = append(result, bytes[r.Intn(len(bytes))])
	}
	return string(result)
}

func GetHtml(link string) (string, error) {
	options := []chromedp.ExecAllocatorOption{
		chromedp.Flag("headless", true), // 是否打开浏览器调试
		chromedp.WindowSize(1200, 900),  //
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36"),
	}
	options = append(chromedp.DefaultExecAllocatorOptions[:], options...)
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), options...)
	defer cancel()
	// 创建chrome实例
	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// var res string
	// err := chromedp.Run(ctx,
	// 	chromedp.Navigate(link),
	// 	chromedp.ActionFunc(func(ctx context.Context) error {
	// 		node, err := dom.GetDocument().Do(ctx)
	// 		if err != nil {
	// 			return err
	// 		}
	// 		res, err = dom.GetOuterHTML().WithNodeID(node.NodeID).Do(ctx)
	// 		return err
	// 	}),
	// )
	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(link),                        // 自动等 load 事件
		chromedp.WaitVisible("body", chromedp.ByQuery), // 等 body 可见（基本渲染完成）
		// chromedp.Sleep(6*time.Second),                       // 如果上面还不够，可加短暂等待（不推荐长期依赖）
		chromedp.OuterHTML("html", &html, chromedp.ByQuery), // 获取完整 <html>...</html>
	)
	if err != nil {
		return "", err
	}
	return html, nil
}

func ShortestString(list []string) (shortest string, other []string) {
	if len(list) == 0 {
		return "", other
	}
	shortest = list[0]
	for _, s := range list {
		if len(s) < len(shortest) {
			shortest = s
		}
	}
	other = RemoveItem(list, shortest)
	return shortest, other
}
func RemoveItem(slice []string, item string) []string {
	for i, v := range slice {
		if v == item {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}

func Json2Struct(str string) (string, error) {
	i := strings.NewReader(str)
	ss, err := gojson.Generate(i, gojson.ParseJson, "TestStruct", "gojson", []string{"json"}, false, true)
	if err != nil {
		fmt.Println("err.", err)
		return "", err
	}
	return string(ss), nil
}

func GetSrtPath(path string) string {
	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	title := strings.TrimSuffix(filepath.Base(path), ext)
	srtPath := fmt.Sprintf("%s/%s%s", dir, title, ".srt")
	exi := FileExists(srtPath)
	if exi {
		return srtPath
	}
	return ""
}
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func GetLyricPath(path string) string {
	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	title := strings.TrimSuffix(filepath.Base(path), ext)
	srtPath := fmt.Sprintf("%s/%s%s", dir, title, ".lrc")
	exi := FileExists(srtPath)
	if exi {
		return srtPath
	}
	return ""
}
