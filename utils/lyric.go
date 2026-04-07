package utils

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// 获取歌词内容 localArtist, localSongName
func GetLyricContent(localArtist, localSongName string) (string, error) {
	Logger.Info("获取歌词网歌词")
	var lyricURL = ""
	var err error
	page := 1
	for {
		lyricURL, err = getLyricURL(localArtist, localSongName, page)
		if err != nil {
			Logger.Errorf("获取歌词URL失败: %v", err)
			page += 1
			continue
		}

		break
	}
	if lyricURL == "" {
		return "", fmt.Errorf("歌词链接为空")
	}
	content, err := getLyric(lyricURL)
	if err != nil {
		Logger.Errorf("获取歌词内容失败: %v", err)
		return "", err
	}
	return content, nil
}

func getLyricURL(localArtist, localSongName string, page int) (string, error) {
	Logger.Infof("page.....%d", page)
	// 要抓取的网页（示例用一个简单的博客或新闻站）

	escaped := url.QueryEscape(localSongName)
	if strings.Trim(escaped, " ") == "" || strings.Trim(localArtist, " ") == "" {
		return "", errors.New("歌名不能为空")
	}

	url := fmt.Sprintf("https://zh.followlyrics.com/search?name=%s&type=song&page=%d", escaped, page) // 你可以换成任何你想抓的页面
	Logger.Info("url......", url)
	// 发送 HTTP 请求
	resp, err := http.Get(url)
	if err != nil {
		Logger.Errorf("访问失败 %s: %v", url, err)
		return "", err
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode != 200 {
		Logger.Errorf("发送http请求出错,status code error: %d %s", resp.StatusCode, resp.Status)
		return "", fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	dom, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", err
	}
	// grabSongName := ""
	// grabArtistName := ""
	grabLyricURL := ""

	if dom.Find(".col-lg-12 h3.text-center").Length() > 0 {
		msg := strings.TrimSpace(dom.Find(".col-lg-12 h3.text-center").Text())
		if msg == "没有找到" {
			fmt.Println("这是『没有找到』的提示页")
			return "", nil
		}
	}

	dom.Find("tbody tr").EachWithBreak(func(i int, selection *goquery.Selection) bool {
		// doc, _ := selection.Html()
		// fmt.Println("index:", i, "doc:", doc)

		tds := selection.Find("td")
		if tds.Length() < 4 {
			return false // 跳过不完整的行
		}
		//body > div.container > div:nth-child(3) > div.col-lg-12.mt-2 > table > tbody > tr:nth-child(11) > td:nth-child(1) > a
		// 按列索引提取（从 0 开始）
		songSel := tds.Eq(0).Find("a").First()
		// body > div.container > div:nth-child(3) > div.col-lg-12.mt-2 > table > tbody > tr:nth-child(3) > td:nth-child(2) > a:nth-child(2)
		// body > div.container > div:nth-child(3) > div.col-lg-12.mt-2 > table > tbody > tr:nth-child(3) > td:nth-child(2) > a:nth-child(1)
		artistSel := tds.Eq(1).Find("a").First()
		artistLen := tds.Eq(1).Find("a").Length()
		// Logger.Info("artistLen......", artistLen)
		onlineArtistArr := []string{}
		for k := range artistLen {
			artistSel := tds.Eq(1).Find("a").Eq(k)
			onlineArtistName, _ := extractLink(artistSel)
			// Logger.Info("onlineArtistName......", onlineArtistName)
			onlineArtistArr = append(onlineArtistArr, strings.ToLower(onlineArtistName))
		}
		// albumSel := tds.Eq(2).Find("a").First()
		lyricSel := tds.Eq(3).Find("a").First()

		onlineSongName, _ := extractLink(songSel)
		onlineArtistName, _ := extractLink(artistSel)

		localArtistArr := ConvertArtist(localArtist)

		// albumName, albumURL := extractLink(albumSel)
		_, lyricURL := extractLink(lyricSel)
		// if onlineSongName == localSongName && onlineArtistName == localArtist {
		// 	fmt.Printf("找到匹配项！歌名: %s, 歌手: %s, 歌词链接: %s\n", onlineSongName, onlineArtistName, lyricURL)
		// 	grabSongName = onlineSongName
		// 	grabArtistName = onlineArtistName
		// 	grabLyricURL = lyricURL
		// 	// 这里可以添加更多操作，比如访问歌词链接等
		// 	return false // ← 这行会立即停止后续迭代
		// }

		if IsContain(onlineSongName, localSongName) && EqualIgnoreOrderStrings(onlineArtistArr, localArtistArr) {
			Logger.Infof("找到匹配项！歌名: %s, 歌手: %s, 歌词链接: %s\n", onlineSongName, onlineArtistName, lyricURL)
			// grabSongName = onlineSongName
			// grabArtistName = onlineArtistName
			grabLyricURL = lyricURL
			return false
		}

		return true // 继续下一个 tr
	})

	if grabLyricURL == "" {
		return "", errors.New("没有找到匹配的歌曲和歌手")
	}
	// if grabSongName != "" && grabArtistName != "" && grabLyricURL != "" {
	// 	Logger.Infof("最终结果：歌名: %s, 歌手: %s, 歌词链接: %s\n", grabSongName, grabArtistName, grabLyricURL)
	// } else {
	// 	Logger.Errorf("没有找到匹配的歌曲和歌手，正在尝试下一页...文件名: %s - %s", localArtist, localSongName)
	// 	// getLyricURL(localArtist, localSongName, page+1)
	// }
	return grabLyricURL, nil
}

// 辅助函数：提取 <a> 的文本和 href（去掉多余空格）
func extractLink(s *goquery.Selection) (text, href string) {
	if s.Length() == 0 {
		return "", ""
	}
	text = strings.TrimSpace(s.Text())
	href, _ = s.Attr("href")
	return text, href
}

func getLyric(lyricURL string) (string, error) {

	Logger.Infof("歌词url:%s", lyricURL)
	// 发送 HTTP 请求
	resp, err := http.Get(lyricURL)
	if err != nil {
		Logger.Errorf("访问失败 %s: %v", lyricURL, err)
		return "", err
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode != 200 {
		Logger.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
		return "", err
	}

	dom, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		Logger.Errorf("goquery.NewDocumentFromReader,err:%v", err)
		return "", err
	}

	href := ""
	exist := false
	dom.Find(".table-hover tbody tr td a").EachWithBreak(func(i int, selection *goquery.Selection) bool {
		if selection.Text() == "LRC" {
			href, exist = selection.Attr("href")
			if !exist {
				Logger.Errorf("解析lrc href链接不存在")
				return false
			}
		}
		return true // 继续下一个 tr
	})
	// https://zh.followlyrics.com/lyrics/37405/lrc
	// re := dom.Find("body > div.container > div:nth-child(2) > div.col-md-8 > div > div > table > tbody > tr:nth-child(4) > td:nth-child(2) > a:nth-child(2)")
	// href, exist := re.Attr("href")
	if href == "" {
		return "", fmt.Errorf("not found")
	}
	lyrics := fmt.Sprintf("https://zh.followlyrics.com%s", href)
	resp2, err := http.Get(lyrics)
	if err != nil {
		Logger.Errorf("访问失败 %s: %v", lyrics, err)
		return "", err
	}
	defer resp2.Body.Close()

	bodyBytes, err := io.ReadAll(resp2.Body)
	if err != nil {
		Logger.Errorf("io.ReadAll,err:%v", err)
		return "", err
	}
	// 转成字符串并打印
	bodyString := string(bodyBytes)
	return bodyString, nil
}
