package utils

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"mytools/global"

	"github.com/PuerkitoBio/goquery"
	"github.com/h2non/filetype"
	ffmpeg "github.com/u2takey/ffmpeg-go"
)

// ffmpeg -i "https://cdn.cdnkdjs.com/get_file/3/a853667df523032eebff8e8fedbf0b42/122000/122830/122830.mp4?t=1772723370&m=gnhEfptwx79Ckh9b6pVXlQ" -c copy "真实乱伦门事件给姐姐下药乱伦毁三观.mp4"

func SimpleDownloadMp4Video(outputDir, file string) error {
	EnsureDir([]string{outputDir})
	list, err := ReadFile(file, -1)
	if err != nil {
		return err
	}
	videoList := []string{}
	for _, url := range list {
		videoList = append(videoList, url)
	}

	for _, row := range videoList {
		if strings.TrimSpace(row) == "" {
			continue
		}
		arr := strings.Split(row, ",")
		if len(arr) != 2 {
			continue
		}
		title := arr[0]
		link := arr[1]
		// html, err := HttpGet(link)
		// if err != nil {
		// 	Logger.Errorf("HttpGet,err:%v", err)
		// 	continue
		// }
		// title, err := GetTitle(html)
		// urlList := FindUrlArr(html)
		t := fmt.Sprintf("%s_%03d.mp4", title, 1)
		newTitle := filepath.Join(outputDir, t)
		err = DownloadVideo(newTitle, link)
		if err != nil {
			Logger.Errorf("下载视频出错:%v", err)
			continue
		} else {
			Logger.Infof("下载视频成功:%s", newTitle)
		}
	}
	return nil
}

func SimpleDownloadVideo(title, videoAddress, outputDir string) error {
	EnsureDir([]string{outputDir})

	// html, err := HttpGet(link)
	// if err != nil {
	// 	Logger.Errorf("HttpGet,err:%v", err)
	// 	continue
	// }
	// title, err := GetTitle(html)
	// urlList := FindUrlArr(html)
	t := fmt.Sprintf("%s_%03d.mp4", title, 1)
	newTitle := filepath.Join(outputDir, t)
	err := DownloadVideo(newTitle, videoAddress)
	if err != nil {
		Logger.Errorf("下载视频出错:%v", err)
		return err
	} else {
		Logger.Infof("下载视频成功:%s", newTitle)
	}
	return nil
}

func GetAudioUrl(content, ext string) string {
	// 方案1：最推荐（非贪婪 + 预查包含m3u8）
	reg := fmt.Sprintf(`"([^"]*%s[^"]*)"`, ext)
	re := regexp.MustCompile(reg)
	url := ""
	matches := re.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		// fmt.Println("完整匹配:", match[0]) // 带引号
		if IsValidURL(match[1]) {
			fmt.Println("提取内容:", match[1]) // 不带引号
			url = match[1]
			url = strings.ReplaceAll(url, "amp;", "")
			break
		}
		// break
	}
	return url
}

func IsValidURL(s string) bool {
	// ParseRequestURI 要求是绝对 URL（必须有 scheme，如 http/https）
	u, err := url.ParseRequestURI(s)
	if err != nil {
		return false
	}
	// 额外检查：通常我们只接受 http/https（避免 ftp/file 等）
	// 可以根据需求去掉这一行
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	// 可选：要求必须有 Host（防止 "http://" 这种无效的）
	if u.Host == "" {
		return false
	}
	return true
}

func SimpleDownloadM3U8Video(outputDir, urlFile string) error {
	EnsureDir([]string{outputDir})
	list, err := ReadFile(urlFile, -1)
	if err != nil {
		return err
	}
	videoList := []string{}
	for _, url := range list {
		videoList = append(videoList, url)
	}

	for _, url := range videoList {
		if strings.TrimSpace(url) == "" {
			continue
		}
		html, err := HttpGet(url)
		if err != nil {
			Logger.Errorf("HttpGet,err:%v", err)
			continue
		}
		title, err := GetTitle(html)
		if err != nil || title == "" {
			title = GetRandomString(10)
		}
		urlList := FindUrlArr(html)
		for k, u := range urlList {
			t := fmt.Sprintf("%s_%03d.mp4", title, k+1)
			newTitle := filepath.Join(outputDir, t)
			err = DownloadVideo(newTitle, u)
			if err != nil {
				Logger.Errorf("下载视频出错:%v", err)
				continue
			} else {
				Logger.Infof("下载视频成功:%s", newTitle)
			}
		}
	}
	return nil
}

func DownloadVideo(title, urlStr string) error {
	return ffmpeg.Input(urlStr).
		Output(title, ffmpeg.KwArgs{"c": "copy"}).
		WithErrorOutput(os.Stderr). // 顯示錯誤
		OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
		Run()
}

func HttpGet(u string) (string, error) {
	// fire a http request: client --> middle proxy --> end proxy --> internet
	proxyUrl := "http://127.0.0.1:7897"
	request, err := http.NewRequest("GET", u, nil)
	if err != nil {
		Logger.Errorf("new request failed:%v", err)
		return "", err
	}
	tr := &http.Transport{Proxy: func(req *http.Request) (*url.URL, error) { return url.Parse(proxyUrl) }}
	client := &http.Client{Transport: tr}
	rsp, err := client.Do(request)
	if err != nil {
		Logger.Errorf("get rsp failed:%v", err)
		return "", err
	}
	defer rsp.Body.Close()
	data, _ := io.ReadAll(rsp.Body)

	if rsp.StatusCode != http.StatusOK {
		Logger.Errorf("status %d, data %s", rsp.StatusCode, data)
		return "", err
	}
	return string(data), nil
}

type VideoInfo struct {
	Title string
	Url   string
}

func FindUrlArr(content string) []string {
	re := regexp.MustCompile(`"([^"]*m3u8[^"]*)"`)
	matches := re.FindAllStringSubmatch(content, -1)
	urlList := []string{}
	for _, match := range matches {
		// fmt.Println("完整匹配:", match[0]) // 带引号
		// fmt.Println("提取内容:", match[1]) // 不带引号
		newUrl := strings.ReplaceAll(match[1], "\\", "")
		urlList = append(urlList, newUrl)
	}
	return urlList
}

func GetTitle(html string) (string, error) {
	// <meta property="og:title" content="抖音网红 赛琳cc 外网卖片约炮圈钱 粉丝重金加V后竟被拉黑 卖逼妓女毫无职业道德！"/>
	dom, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		Logger.Error("goquery,err:%v", err)
		return "", err
	}
	title := ""
	dom.Find("meta").EachWithBreak(func(i int, selection *goquery.Selection) bool {
		property, _ := selection.Attr("property")
		if strings.Contains(property, "title") {
			fmt.Println("index:", i, "property:", property)
			title, _ = selection.Attr("content")
			return false
		}
		return true
	})
	arr := strings.Split(title, "|")
	if len(arr) > 0 {
		title = arr[0]
	}
	return title, nil
}

func AviToMP4(inputDir string, isDel bool) error {
	Logger.Infof("avi转mp4,开始批量修改目录：%s\n", inputDir)

	count := 0
	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		currentDir := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", currentDir, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".avi" {
			return nil
		}
		err = Avi2Mp4(path, currentDir, info)
		if err == nil && isDel {
			os.Remove(path)
		}
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个视频文件。\n", count)
	return nil
}
func VideoToMP4(inputDir, ext string, isDel bool) error {
	Logger.Infof("wav转flac,开始批量修改目录：%s\n", inputDir)

	count := 0
	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		// fileExt := strings.ToLower(filepath.Ext(path))
		// if ext != fileExt {
		// 	return nil
		// }

		flag := IsVideoFile(path)

		fmt.Println("是视频文件吗？", flag)
		if !flag {
			return nil
		}

		// 如果想知道具体类型
		kind, _ := filetype.MatchFile(path)
		fmt.Println("文件类型:", kind.Extension, kind.MIME.Value)
		if kind.Extension == ext {
			return nil
		}

		switch ext {
		case "mp4":
			err = Video2Mp4(path, newPath, info)

		}
		if err == nil && isDel {
			os.Remove(path)
		}
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个视频文件。\n", count)
	return nil
}

// ffmpeg -i input.avi -c:v copy -c:a copy -y output.mp4
// ffmpeg -i "/Users/hlj/tmp/aaa_doc/[MAD-32]수황(兽皇)19.avi" -c:v copy -c:a copy -y "/Users/hlj/tmp/aaa_doc/[MAD-32]수황(兽皇)19.mp4"
func Avi2Mp4(path, outputDir string, info os.FileInfo) error {
	nameWithoutExt := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
	outputPath := filepath.Join(outputDir, nameWithoutExt+".mp4")
	// err := cmd.Run()
	err := ffmpeg.Input(path).Output(outputPath,
		ffmpeg.KwArgs{
			"c:a": "copy",
			"c:v": "copy",
		}).
		WithErrorOutput(os.Stderr). // 顯示錯誤
		OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
		Run()
	if err != nil {
		return err
	}
	return nil
}

// ffmpeg -i "a.avi" -c:v libx264 -preset slow -crf 18 -c:a aac -b:a 128k "a.mp4"

// ffmpeg -i "a.avi" -c:v libx264 -preset medium -crf 23 -c:a aac -b:a 128k -movflags +faststart "a.mp4"

// mpg wmv rmvb rm 转 mp4
func Video2Mp4(path, outputDir string, info os.FileInfo) error {
	nameWithoutExt := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
	outputPath := filepath.Join(outputDir, nameWithoutExt+".mp4")
	// err := ffmpeg.Input(path).Output(outputPath,
	// 	ffmpeg.KwArgs{
	// 		"crf":    "18",
	// 		"preset": "slow",
	// 		"c:v":    "libx264",
	// 		"c:a":    "aac",
	// 		"b:a":    "128k",
	// 	}).
	// 	WithErrorOutput(os.Stderr). // 顯示錯誤
	// 	OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
	// 	Run()

	err := ffmpeg.Input(path).Output(outputPath,
		ffmpeg.KwArgs{
			"crf":      "23",
			"preset":   "medium",
			"c:v":      "libx264",
			"c:a":      "aac",
			"b:a":      "128k",
			"movflags": "+faststart",
		}).
		WithErrorOutput(os.Stderr). // 顯示錯誤
		OverWriteOutput().SetFfmpegPath(global.FFmpegPath).
		Run()
	if err != nil {
		return err
	}
	return nil
}

/*
ffmpeg -i "/Users/hlj/tmp/aaa_doc/STARS-174.mkv" \
       -i "/Users/hlj/tmp/aaa_doc/STARS-174-zh-CN.srt" \
       -i "/Users/hlj/tmp/aaa_doc/STARS-174-en.srt" \
       -map 0 -map 1 -map 2 \
       -c copy \
	   -c:s srt \
	   -sub_charenc UTF-8 \
       -metadata:s:s:0 language="中文字幕" \
       -metadata:s:s:1 language="英文字幕" \
       "/Users/hlj/tmp/aaa_doc/STARS-174_out.mkv" -y



ffmpeg -i "/Users/hlj/tmp/aaa_doc/STARS-174.mkv" -i "/Users/hlj/tmp/aaa_doc/STARS-174-zh-CN.srt" -c copy -c:s srt "/Users/hlj/tmp/aaa_doc/STARS-174_out.mkv" -y


ffmpeg -i "/Users/hlj/tmp/aaa_doc/STARS-174.mkv" \
       -i "/Users/hlj/tmp/aaa_doc/STARS-174-zh-CN.srt" \
       -map 0 -map 1  \
       -c copy \
	   -c:s srt \
        -metadata:s:s:0 language="中文字幕" \
       "/Users/hlj/tmp/aaa_doc/STARS-174_out.mkv" -y





mp4

ffmpeg -i "/Users/hlj/tmp/aaa_doc/真实鬼父妈妈录像强奸女儿被内射流产多次2_001.mp4" \
       -i "/Users/hlj/tmp/aaa_doc/STARS-174-zh-CN.srt" \
       -map 0 -map 1  \
       -c copy \
	   -c:s mov_text \
        -metadata:s:s:0 language="中文字幕" \
       "/Users/hlj/tmp/aaa_doc/真实鬼父妈妈录像强奸女儿被内射流产多次2_001.mp4_out.mp4" -y


ffmpeg -i "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Blood.On.The.Dance.Floor].MV.(HIStory.Vol.II.-.2.07).(DVDrip).mp4" \
       -i "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Blood.On.The.Dance.Floor].MV.(HIStory.Vol.II.-.2.07).(DVDrip).srt" \
       -c copy \
	   -c:s mov_text \
 	    -metadata:s:s:0 language=chi \
         "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Blood.On.The.Dance.Floor].MV.(HIStory.Vol.II.-.2.07).(DVDrip)_out.mp4" -y




ffmpeg -i "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Blood.On.The.Dance.Floor].MV.(HIStory.Vol.II.-.2.07).(DVDrip).mp4" -i "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Blood.On.The.Dance.Floor].MV.(HIStory.Vol.II.-.2.07).(DVDrip).srt" \
-c:v copy -c:a copy -c:s mov_text \
-metadata:s:s:0 title="中文字幕" \
-metadata:s:s:0 language=chi \
"/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Blood.On.The.Dance.Floor].MV.(HIStory.Vol.II.-.2.07).(DVDrip)_out.mp4"


*/

func EmbedFileSrtToVideo(inputDir string) error {
	fmt.Printf("开始批量修改目录：%s\n", inputDir)
	count := 0
	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		if !IsVideoFile(path) {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))

		subtitleFile := GetSrtPath(path)
		if subtitleFile == "" {
			Logger.Errorf("没有字幕文件 %s", subtitleFile)
			return nil
		}

		switch ext {
		case ".mp4":
			err = EmbedFileSrtToMP4(path, subtitleFile)
		case ".mkv":
			err = EmbedSubtitleToMkv(path, subtitleFile)
		}
		if err != nil {
			return nil
		}
		os.Remove(subtitleFile)
		//---------------------------------------------------------------------

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})
	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return nil
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func ModifyFilename(subtitleDir, vidoeDir string) error {
	fmt.Printf("开始批量修改目录：%s\n", subtitleDir)
	count := 0
	err := filepath.Walk(subtitleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}

		assFilename := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))

		videoFilename := GetFilename("/Volumes/西数1T/绝望主妇_new", assFilename)

		if videoFilename != "" {
			fmt.Println("assFilename....", assFilename, "videoFilename...", videoFilename)

			fileDir := filepath.Dir(path)
			newPath := fileDir + "/" + videoFilename + filepath.Ext(info.Name())
			os.Rename(path, newPath)
			fmt.Println("newPath..........", newPath)

		}

		//---------------------------------------------------------------------

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})
	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return nil
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func GetFilename(dir, name string) string {
	fmt.Printf("开始批量修改目录：%s\n", dir)
	filename := ""
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		ext := filepath.Ext(info.Name())
		if ext != ".mkv" {
			return nil
		}
		fmt.Println("ext...............", ext)

		title := strings.TrimSuffix(filepath.Base(info.Name()), ext)

		if strings.Contains(title, name) {
			filename = title
		}
		return nil
	})
	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return ""
	}
	return filename
}
