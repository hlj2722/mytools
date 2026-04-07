package utils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func getLrc(songMid string) string {
	var data Lrcjson
	s := "https://c.y.qq.com/lyric/fcgi-bin/fcg_query_lyric.fcg?songmid=" + songMid
	sss := string(GET(s))
	if len(sss) == 0 {
		return sss
	}
	sss = strings.Replace(sss, "MusicJsonCallback(", "", -1)
	sss = strings.Replace(sss, ")", "", -1)
	sData := []byte(sss)
	// 将字节切片映射到指定结构上
	err := json.Unmarshal(sData, &data)
	if err != nil {
		fmt.Println(err)
	}
	//fmt.Println(data.Lyric)
	// base64解码歌词，返回字符串
	lyric, err := base64.StdEncoding.DecodeString(data.Lyric)
	if err != nil {
		fmt.Println(err)
	}
	return string(lyric)
}

func getSongInfo(word, num string) string {
	urlword :=
		"https://u.y.qq.com/cgi-bin/musicu.fcg?pcachetime=" + strconv.FormatInt(time.Now().UnixMilli(), 10)
	data := "{\n   \"comm\" : {\n      \"_channelid\" : \"0\",\n      \"_os_version\" : \"6.1.7601-2%2C+Service+Pack+1\",\n      \"authst\" : \"\",\n      \"ct\" : \"19\",\n      \"cv\" : \"1873\",\n      \"guid\" : \"\",\n      \"patch\" : \"118\",\n      \"psrf_access_token_expiresAt\" : 0,\n      \"psrf_qqaccess_token\" : \"\",\n      \"psrf_qqopenid\" : \"\",\n      \"psrf_qqunionid\" : \"\",\n      \"tmeAppID\" : \"qqmusic\",\n      \"tmeLoginType\" : 2,\n      \"uin\" : \"0\",\n      \"wid\" : \"0\"\n   },\n   \"music.search.SearchCgiService\" : {\n      \"method\" : \"DoSearchForQQMusicDesktop\",\n      \"module\" : \"music.search.SearchCgiService\",\n      \"param\" : {\n         \"grp\" : 1,\n         \"num_per_page\" : " + num + ",\n         \"page_num\" : 1,\n         \"query\" : \"" + word + "\",\n         \"remoteplace\" : \"txt.newclient.top\",\n         \"search_type\" : 0,\n         \"searchid\" : \"\"\n      }\n   }\n}"
	urls := string(POST(urlword, strings.NewReader(data)))
	if len(urls) == 0 {
		return urls
	}
	urls = strings.Replace(urls, "<em>", "", -1)
	urls = strings.Replace(urls, "</em>", "", -1)
	urls = strings.Replace(urls, "callback({", "{", -1)
	urls = strings.Replace(urls, "})", "}", -1)
	urls = strings.Replace(urls, "music.search.SearchCgiService", "music", -1)

	return urls
}

func RenameFilename(inputDir, oldName, newName string) error {
	Logger.Infof("ape转flac,开始批量修改目录：%s\n", inputDir)

	EnsureDir([]string{
		inputDir,
	})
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

		if strings.Contains(path, oldName) {
			newName := strings.Replace(info.Name(), oldName, newName, 1)
			// 重命名文件
			newPath := filepath.Dir(path) + "/" + newName
			err = os.Rename(path, newPath)
			if err != nil {
				return err
			}
			count++
			fmt.Println("重命名成功--->", newPath)
		} else {
			fmt.Println("不需要重命名.......->", path)
		}

		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个文件。\n", count)
	return nil
}
