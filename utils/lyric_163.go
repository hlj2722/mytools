package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/bitly/go-simplejson"
	"github.com/levigross/grequests/v2"
)

/*
	lyricContent, err := GetLyric163("陈奕迅&王菲", "因为爱情")
	if err != nil {
		fmt.Println("GetLyric,err:", err)
		return
	}
	fmt.Println("歌词:", lyricContent)
*/
// 获取网易云音乐歌词

func GetLyric163(localArtist, localSongName string) (string, error) {
	Logger.Info("网易云音乐歌词")
	// 花僮 - 浪子闲话
	//黑鸭子 - 向往神鹰
	var songId int64 = 0
	var hasMore bool
	var limit int = 50
	var offset int = 0
	for {
		songId, hasMore = GetSongID(localArtist, localSongName, limit, offset)
		if !hasMore {
			break
		}

		if songId == 0 {
			offset = limit + offset
			continue
		} else if songId > 0 {
			break
		}
		// if hasMore && songId == 0 {
		// 	continue
		// }
	}
	if songId == 0 {
		return "", errors.New("id不存在")
	}
	content, err := GetLyricBySongID(songId)
	if err != nil {
		return "", err
	}
	return content, nil
}

func GetSongID(localArtist, localSongName string, limit, offset int) (int64, bool) {
	//获取id  http://music.163.com/api/search/get?s=%E6%B0%B4%E6%89%8B&type=1&limit=50&offset=1
	//获取歌词 http://music.163.com/api/song/lyric?id=1298515991&lv=1&kv=1&tv=-1

	songEscape := url.QueryEscape(localSongName)
	urlEscape := fmt.Sprintf("http://music.163.com/api/search/get?s=%s&type=1&limit=%d&offset=%d", songEscape, limit, offset)
	fmt.Println("请求URL:", urlEscape)

	res, err := grequests.Get(context.Background(), urlEscape,
		grequests.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36"),
	)

	if err != nil {
		fmt.Println("err:", err)
		return 0, false
	}

	info := SongInfo{}
	err = json.Unmarshal(res.Bytes(), &info)

	js, err := simplejson.NewJson(res.Bytes())
	if err != nil {
		fmt.Println("simplejson.NewJson,err:", err)
		return 0, false
	}

	songList := js.Get("result").Get("songs")
	var songId int64 = 0
	hasMore := js.Get("result").Get("hasMore").MustBool()
	for k := range songList.MustArray() {

		id := songList.GetIndex(k).Get("id").MustInt64()
		onlineSongName := songList.GetIndex(k).Get("name").MustString()
		onlineArtistList := songList.GetIndex(k).Get("artists").MustArray()
		// artistList := songList.GetIndex(k).Get("artists").GetIndex(0).Get("name").MustString()
		onlineArtistArr := []string{}
		for j := range onlineArtistList {
			artist := songList.GetIndex(k).Get("artists").GetIndex(j).Get("name").MustString()
			onlineArtistArr = append(onlineArtistArr, strings.ToLower(artist))
		}
		duration := songList.GetIndex(k).Get("duration")
		localArtistArr := ConvertArtist(localArtist)

		flag := EqualIgnoreOrderStrings(onlineArtistArr, localArtistArr)
		Logger.Infof("localSongName:%s, onlineSongName:%s,localArtistArr:%s,onlineArtistArr:%s,flag:%v", localSongName, onlineSongName, localArtistArr, onlineArtistArr, flag)
		Logger.Info("onlineArtistArr len....", len(onlineArtistArr), len(localArtistArr))
		if IsContain(onlineSongName, localSongName) && EqualIgnoreOrderStrings(onlineArtistArr, localArtistArr) {
			fmt.Printf("ID:%v,歌手:%v,歌名:%s,时长:%d\n", id, localArtistArr, onlineSongName, duration.MustInt64())
			songId = id
			break
		}
	}
	if songId == 0 {
		return 0, hasMore
	}
	return songId, hasMore
}

// 获取歌词
func GetLyricBySongID(songID int64) (string, error) {
	// http://music.163.com/api/song/lyric?id=1298515991&lv=1&kv=1&tv=-1
	u := fmt.Sprintf("http://music.163.com/api/song/lyric?id=%v&lv=1&kv=1&tv=-1", songID)
	res, err := grequests.Get(context.Background(), u,
		grequests.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36"),
	)
	if err != nil {
		return "", err
	}

	js, err := simplejson.NewJson(res.Bytes())
	if err != nil {
		return "", err
	}
	content := js.Get("lrc").Get("lyric").MustString()
	return content, nil
}

type SongInfo struct {
	Result struct {
		Songs []struct {
			Album struct {
				PublishTime int64 `json:"publishTime"`
				Size        int   `json:"size"`
				Artist      struct {
					Img1V1URL string        `json:"img1v1Url"`
					MusicSize int           `json:"musicSize"`
					AlbumSize int           `json:"albumSize"`
					Img1V1    int           `json:"img1v1"`
					Name      string        `json:"name"`
					Alias     []interface{} `json:"alias"`
					ID        int           `json:"id"`
					PicID     int           `json:"picId"`
				} `json:"artist"`
				CopyrightID int    `json:"copyrightId"`
				Name        string `json:"name"`
				ID          int    `json:"id"`
				PicID       int64  `json:"picId"`
				Mark        int    `json:"mark"`
				Status      int    `json:"status"`
			} `json:"album"`
			Fee      int `json:"fee"`
			Duration int `json:"duration"`
			Rtype    int `json:"rtype"`
			Ftype    int `json:"ftype"`
			Artists  []struct {
				Img1V1URL string        `json:"img1v1Url"`
				MusicSize int           `json:"musicSize"`
				AlbumSize int           `json:"albumSize"`
				Img1V1    int           `json:"img1v1"`
				Name      string        `json:"name"`
				Alias     []interface{} `json:"alias"`
				ID        int           `json:"id"`
				PicID     int           `json:"picId"`
			} `json:"artists"`
			CopyrightID int      `json:"copyrightId"`
			Mvid        int      `json:"mvid"`
			Name        string   `json:"name"`
			Alias       []string `json:"alias"`
			ID          int      `json:"id"`
			Mark        int64    `json:"mark"`
			Status      int      `json:"status"`
			TransNames  []string `json:"transNames,omitempty"`
		} `json:"songs"`
		HasMore   bool `json:"hasMore"`
		SongCount int  `json:"songCount"`
	} `json:"result"`
	Code int `json:"code"`
	Trp  struct {
		Rules []string `json:"rules"`
	} `json:"trp"`
}

// 字符串切片专用
func EqualIgnoreOrderStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	newA := []string{}
	for _, item := range a {
		newA = append(newA, FormatString(item))
	}
	newB := []string{}
	for _, item := range b {
		newB = append(newB, FormatString(item))
	}
	aa := append([]string(nil), newA...) // 简洁拷贝
	bb := append([]string(nil), newB...)
	sort.Strings(aa)
	sort.Strings(bb)
	return slices.Equal(aa, bb) // 或手写循环
}

func FormatString(s string) string {
	// 只保留字母、数字（英文 + 中文 + 其他语言字母都保留）
	re := regexp.MustCompile(`[^\p{L}\p{N}]+`)
	return re.ReplaceAllString(s, "")
}
