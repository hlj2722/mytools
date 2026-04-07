package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/bitly/go-simplejson"
)

func GetSongInfoByQQ(artist, title string) (*QQSongInfo, error) {
	title, err := FormatStr(title)
	if err != nil {
		return nil, err
	}

	artist, err = FormatStr(artist)
	if err != nil {
		return nil, err
	}

	keys := fmt.Sprintf("%v-%v", artist, title)

	if title == "" {
		return nil, errors.New("HAVE NO TITLE")
	}
	num := 0
	var mj MusicjsonN
	// 缓存中没有，则从QQ音乐中获取
	err = json.Unmarshal([]byte(getSongInfo(keys, fmt.Sprint(num))), &mj)
	//fmt.Println(err, mj)
	if err != nil {
		return nil, err
	}
	returnMsg := []byte{}
	// 获取到歌词
	if len(mj.MusicSearchSearchCgiService.Data.Body.Song.List) > 0 {
		// 返回所有歌词，提供选择
		var lrcLists []QQSongInfo
		//  JSON.music.data.body.song.list[0].album.mid
		for _, v := range mj.MusicSearchSearchCgiService.Data.Body.Song.List {
			lrc := getLrc(v.Mid)
			lrc = strings.ReplaceAll(lrc, "[by:]", "[by: Jiangwe Leo QQLrc]")

			albumImage := &AlbumImage{}
			if v.Album.Mid != "" {
				albumImage = &AlbumImage{
					Large:  fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R800x800M000%s.jpg", v.Album.Mid),
					Middle: fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R500x500M000%s.jpg", v.Album.Mid),
					Small:  fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R300x300M000%s.jpg", v.Album.Mid),
				}
			}

			lrcLists = append(lrcLists, QQSongInfo{
				Id:         v.Mid,
				AlbumId:    v.Album.Mid,
				AlbumImage: albumImage,
				AlbumName:  v.Album.Name,
				Title:      v.Title,
				Artist:     artist,
				Lyrics:     lrc,
				Date:       v.TimePublic,
			})
		}
		returnMsg, err = json.Marshal(lrcLists)
		if err != nil {
			return nil, err
		}
	}
	js, err := simplejson.NewJson(returnMsg)
	if err != nil {
		return nil, err
	}
	lyricsList := js.MustArray()

	songInfo := &QQSongInfo{}
	for k, _ := range lyricsList {
		onlineTitle := js.GetIndex(k).Get("title").MustString()
		onlineArtist := js.GetIndex(k).Get("artist").MustString()

		onlineTitle, err = FormatStr(onlineTitle)
		if err != nil {
			continue
		}

		onlineArtist, err = FormatStr(onlineArtist)
		if err != nil {
			continue
		}

		fmt.Println("(strings.Contains(title, onlineTitle)....", title, onlineTitle)
		fmt.Println("artist == onlineArtist.....", artist == onlineArtist)

		if (strings.Contains(title, onlineTitle) || strings.Contains(onlineTitle, title)) && artist == onlineArtist {
			lyrics := js.GetIndex(k).Get("lyrics").MustString()
			if strings.TrimSpace(lyrics) != "" && !strings.Contains(lyrics, "此歌曲为没有填词的纯音乐，请您欣赏") {
				info, err := js.GetIndex(k).MarshalJSON()
				if err != nil {
					Logger.Error(" js.GetIndex(k).MarshalJSON(),err:", err)
					continue
				}
				err = json.Unmarshal([]byte(info), &songInfo)
				if err != nil {
					Logger.Error("json.Unmarshal,err:", err)
					continue
				}
				break
			}
		}
	}
	return songInfo, nil
}

// func GetLyricsByQQ(artist, title string) (lyrics string, err error) {
// 	Logger.Info("获取QQ音乐歌词")

// 	title, err = FormatStr(title)
// 	if err != nil {
// 		return "", err
// 	}

// 	artist, err = FormatStr(artist)
// 	if err != nil {
// 		return "", err
// 	}

// 	keys := fmt.Sprintf("%v-%v", artist, title)

// 	if title == "" {
// 		return "", errors.New("HAVE NO TITLE")
// 	}
// 	num := 0
// 	var mj MusicjsonN
// 	// 缓存中没有，则从QQ音乐中获取
// 	err = json.Unmarshal([]byte(getSongInfo(keys, fmt.Sprint(num))), &mj)
// 	//fmt.Println(err, mj)
// 	if err != nil {
// 		return "", err
// 	}
// 	returnMsg := []byte{}
// 	// 获取到歌词
// 	if len(mj.MusicSearchSearchCgiService.Data.Body.Song.List) > 0 {
// 		// 返回所有歌词，提供选择
// 		var lrcLists []QQSongInfo
// 		for _, v := range mj.MusicSearchSearchCgiService.Data.Body.Song.List {
// 			lrc := getLrc(v.Mid)
// 			lrc = strings.ReplaceAll(lrc, "[by:]", "[by: Jiangwe Leo QQLrc]")

// 			albumImage := &AlbumImage{}
// 			if v.Album.Mid != "" {
// 				albumImage = &AlbumImage{
// 					Large:  fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R800x800M000%s.jpg", v.Album.Mid),
// 					Middle: fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R500x500M000%s.jpg", v.Album.Mid),
// 					Small:  fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R300x300M000%s.jpg", v.Album.Mid),
// 				}
// 			}

// 			lrcLists = append(lrcLists, QQSongInfo{
// 				Id:         v.Mid,
// 				AlbumId:    v.Album.Mid,
// 				AlbumImage: albumImage,
// 				AlbumName:  v.Album.Name,
// 				Title:      v.Title,
// 				Artist:     artist,
// 				Lyrics:     lrc,
// 			})
// 		}
// 		returnMsg, err = json.Marshal(lrcLists)
// 		if err != nil {
// 			return "", err
// 		}
// 	}
// 	js, err := simplejson.NewJson(returnMsg)
// 	if err != nil {
// 		return "", err
// 	}
// 	lyricsList := js.MustArray()
// 	for k, _ := range lyricsList {
// 		onlineTitle := js.GetIndex(k).Get("title").MustString()
// 		onlineArtist := js.GetIndex(k).Get("artist").MustString()

// 		onlineTitle, err = FormatStr(onlineTitle)
// 		if err != nil {
// 			continue
// 		}

// 		onlineArtist, err = FormatStr(onlineArtist)
// 		if err != nil {
// 			continue
// 		}
// 		if (strings.Contains(title, onlineTitle) || strings.Contains(onlineTitle, title)) && artist == onlineArtist {
// 			js.GetIndex(k).MarshalJSON()

// 			lyrics = js.GetIndex(k).Get("lyrics").MustString()
// 			if strings.TrimSpace(lyrics) != "" && !strings.Contains(lyrics, "此歌曲为没有填词的纯音乐，请您欣赏") {
// 				break
// 			}
// 		}
// 	}
// 	return lyrics, nil
// }
