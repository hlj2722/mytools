package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"mytools/global"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

// wav转flac
func WavToFlac(inputDir, outputDir string) error {
	Logger.Infof("wav转flac,开始批量修改目录：%s\n", inputDir)

	EnsureDir([]string{
		outputDir,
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

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".wav" {
			return nil
		}
		Wav2Flac(path, outputDir, info)
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func FlacToWav(inputDir, outputDir string) error {
	Logger.Infof("flac转wav,开始批量修改目录：%s\n", inputDir)

	EnsureDir([]string{
		outputDir,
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

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".flac" {
			return nil
		}
		Flac2Wav(path, outputDir, info)
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func ApeToFlac(inputDir, outputDir string) error {
	Logger.Infof("ape转flac,开始批量修改目录：%s\n", inputDir)

	EnsureDir([]string{
		outputDir,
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

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".ape" {
			return nil
		}
		Ape2Flac(path, outputDir, info)
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func ApeToWav(inputDir, outputDir string) error {
	Logger.Infof("ape转wav,开始批量修改目录：%s\n", inputDir)

	EnsureDir([]string{
		outputDir,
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

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".ape" {
			return nil
		}
		Ape2Wav(path, outputDir, info)
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
		return err
	}
	fmt.Printf("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func ApeConvertToWav(dir string) {
	fmt.Printf("开始批量修改目录：%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".ape" {
			return nil
		}
		// wav转falc
		outputFlacDir := newPath

		EnsureDir([]string{
			outputFlacDir,
		})
		Ape2Wav(path, outputFlacDir, info)
		count++
		fmt.Printf("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Error(err)
	}

	fmt.Printf("\n全部完成！共处理 %d 个音频文件。\n", count)
}

// 支持的常见音频格式
func IsAudioFile(ext string) bool {
	supported := map[string]bool{
		".flac": true,
		".mp3":  true,
		".m4a":  true,
		".aac":  true,
		".wav":  true,
		".ogg":  true,
		".opus": true,
		".wma":  true,
		".ape":  true,
	}
	return supported[ext]
}

func IsModifyMetadataFile(ext string) bool {
	supported := map[string]bool{
		".flac": true,
		".mp3":  true,
	}
	return supported[ext]
}

// 修改flac元数据
func ModifyMetadata(dir string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsModifyMetadataFile(ext) {
			return nil
		}

		title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}
		//繁体转简体
		titleAr := strings.Split(title, "-")
		if len(titleAr) != 2 {
			Logger.Errorf("文件名格式不对: %s", title)
			return nil
		}
		localArtist := strings.TrimSpace(titleAr[0])
		localSongName := strings.TrimSpace(titleAr[1])
		// 通过文件名修改 flac 元数据，文件名格式：歌手 - 歌曲.flac
		newArtist := ConvertArtist(localArtist)
		a := strings.Join(newArtist, "&")

		// err = ModifyFlacTagsByFilename(path, a, localSongName)
		err = ModifyFlacMetadata(&Metadata{
			InputFlac: path,
			Artists:   a,
			SongName:  localSongName,
		})
		if err != nil {
			Logger.Errorf("修改失败 %s: %v", path, err)
			return nil
		} else {
			// 获取文件所在目录
			fileDir := filepath.Dir(path)
			newPath := fileDir + "/" + a + " - " + localSongName + filepath.Ext(info.Name())
			os.Rename(path, newPath)
		}
		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

// 修改在线flac元数据
func ModifyOnlineMetadata(dir string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsModifyMetadataFile(ext) {
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}

		title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}
		//繁体转简体
		titleAr := strings.Split(title, "-")
		if len(titleAr) != 2 {
			Logger.Errorf("文件名格式不对: %s", title)
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}

		metadata, err := GetAudioMetadata(path)
		localArtist := metadata.Format.Tags.Artist
		localSongName := metadata.Format.Tags.Title
		if err != nil {
			Logger.Error("GetAudioMetadata,err:", err)
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}
		songInfo, err := GetSongInfoByQQ(localArtist, localSongName)
		if err != nil {
			Logger.Error("GetSongInfoByQQ,err:", err)
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}

		// songInfo, err := GetSongInfoByQQ(localArtist, localSongName)

		newArtist := ConvertArtist(localArtist)
		artists := strings.Join(newArtist, "&")

		if songInfo.AlbumImage == nil {
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}
		meta := &Metadata{
			InputFlac:  path,
			InputCover: songInfo.AlbumImage.Large,
			SongName:   songInfo.Title,
			Artists:    artists,
			Album:      songInfo.AlbumName,
			Lyric:      songInfo.Lyrics,
			Date:       songInfo.Date,
		}
		err = ModifyFlacMetadata(meta)
		if err != nil {
			Logger.Error("ModifyFlacMetadata,err:", err)
			// os.Rename(path, errDir+"/"+info.Name())
			return nil
		}
		// os.Rename(path, outDir+"/"+info.Name())

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

// 修改flac元数据
func ModifyFilenameByMetadata(dir string) error {
	Logger.Infof("开始批量修改目录：%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		js, err := ReadFlacMetaData(path)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}
		title := js.Get("format").Get("tags").Get("title").MustString()
		artist := js.Get("format").Get("tags").Get("artist").MustString()
		if title == "" || artist == "" {
			return nil
		}

		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}

		artist, err = T2S(artist)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}
		artistArr := ConvertArtist(artist)
		artist = strings.Join(artistArr, "&")

		filePath := fmt.Sprintf("%s/%s - %s%s", newPath, artist, title, ext)
		err = os.Rename(path, filePath)
		if err != nil {
			Logger.Errorf("修改文件名失败:[%s],err:%v", filePath)
			return nil
		} else {
			Logger.Infof("修改文件名成功:[%s]", filePath)
		}
		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成! 共处理 %d 个音频文件。\n", count)
	return nil
}

// 修改flac元数据-下划线转空格
func FormatFlagTag(dir, album string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}
		//繁体转简体
		titleAr := strings.Split(title, "-")
		if len(titleAr) != 2 {
			Logger.Errorf("文件名格式不对: %s", title)
			return nil
		}
		localArtist := strings.TrimSpace(titleAr[0])
		localSongName := strings.TrimSpace(titleAr[1])
		localSongName = strings.ReplaceAll(localSongName, "_", " ")
		// 通过文件名修改 flac 元数据，文件名格式：歌手 - 歌曲.flac
		newArtist := ConvertArtist(localArtist)
		a := strings.Join(newArtist, "&")

		// err = ModifyFlacTagsByFilename(path, a, localSongName)
		err = ModifyFlacMetadata(&Metadata{
			InputFlac: path,
			Artists:   a,
			SongName:  localSongName,
			Album:     album,
		})
		if err != nil {
			Logger.Errorf("修改失败 %s: %v", path, err)
			return nil
		} else {
			// 获取文件所在目录
			fileDir := filepath.Dir(path)
			newPath := fileDir + "/" + a + " - " + localSongName + filepath.Ext(info.Name())
			os.Rename(path, newPath)
		}
		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

// 添加歌手
func AddArtist(dir, artist string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}

		newTitle := artist + " - " + title + ext
		newDir := newPath + "/" + newTitle
		os.Rename(path, newDir)

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

// 添加歌手
func FormatFilename(dir string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}

		arr := strings.Split(title, " - ")
		arti := "群星"
		tit := arr[1]

		newtitle := arti + " - " + tit

		newTitle := newtitle + ext
		newDir := newPath + "/" + newTitle
		os.Rename(path, newDir)

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

func ModifyFilenameFromMetadata(dir string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}

		// title, artist, _, err := GetAudioMetadata(path)
		metadata, err := GetAudioMetadata(path)
		artist := metadata.Format.Tags.Artist
		title := metadata.Format.Tags.Title
		if err != nil {
			return nil
		}

		if title == "" || artist == "" {
			return nil
		}

		newtitle := artist + " - " + title

		newTitle := newtitle + ext
		newDir := newPath + "/" + newTitle
		os.Rename(path, newDir)

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

// 清除开头的数字
func ClearNum(dir string) error {
	Logger.Infof("修改flac元数据:%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())
		newTitle := cleanFilenameRe(info.Name())
		newDir := newPath + "/" + newTitle
		os.Rename(path, newDir)

		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成！共处理 %d 个音频文件。\n", count)
	return nil
}

var cleanRe = regexp.MustCompile(`^[\d\s.-]+(.+)$`)

func cleanFilenameRe(name string) string {
	// ^[\d\s.-]+ 匹配开头的一个或多个：数字、空格、点、横杠
	// (.+) 捕获剩下的部分（至少一个字符）
	if m := cleanRe.FindStringSubmatch(name); len(m) == 2 {
		return strings.TrimSpace(m[1]) // 再 trim 一下可能的额外空格
	}
	return name // 匹配失败就原样返回
}

// 繁体转简体
func Traditional2Simple(dir string) error {
	Logger.Infof("开始批量修改目录：%s\n", dir)
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		title, err = T2S(title)
		if err != nil {
			Logger.Error("T2S,err:", err)
			return nil
		}
		//---------------------------------------------------------------------
		//繁体转简体
		titleAr := strings.Split(title, "-")
		if len(titleAr) != 2 {
			Logger.Errorf("文件名格式不对: %s", title)
			return nil
		}
		localArtist := strings.TrimSpace(titleAr[0])
		localSongName := strings.TrimSpace(titleAr[1])

		newArtistArr := ConvertArtist(localArtist)
		newArtist := strings.Join(newArtistArr, "&")

		filePath := fmt.Sprintf("%s/%s - %s%s", newPath, newArtist, localSongName, ext)

		err = os.Rename(path, filePath)
		if err != nil {
			Logger.Errorf("修改文件名失败:[%s],err:%v", filePath)
			return nil
		} else {
			Logger.Infof("修改文件名成功:[%s]", filePath)
		}
		count++
		Logger.Infof("[%d] %s\n", count, filepath.Base(path))
		return nil
	})

	if err != nil {
		Logger.Errorf("filepath.Walk,err:%v", err)
		return err
	}
	Logger.Infof("\n全部完成! 共处理 %d 个音频文件。\n", count)
	return nil
}

/*
flacDir:     待嵌入歌词文件的目录
lyricDir:    已经嵌入歌词的目录
lyricNoneDir:未找到歌词的目录

http://music.163.com/api/search/get?s=%E5%B0%8F%E5%B9%B8%E8%BF%90&type=1&limit=50&offset=0
http://music.163.com/api/song/lyric?id=108468&lv=1&kv=1&tv=-1

https://zh.followlyrics.com/search?name=%s&type=song&page=1

	ffmpeg -i 039.筷子兄弟-父亲.flac -codec copy \
	  -metadata lyrics="$(cat 039.筷子兄弟-父亲.lrc)" \
	  039.筷子兄弟-父亲.flac_with_lyrics.flac
*/
func EmbedLyricToFlac(flacDir, lyricDir, lyricNoneDir string, lyricPlatform int8, forceWrite bool) error {
	EnsureDir([]string{lyricDir, lyricNoneDir})
	fmt.Printf("开始批量修改目录：%s\n", flacDir)
	count := 0
	err := filepath.Walk(flacDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		//---------------------------------------------------------------------
		// title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		// titleAr := strings.Split(title, "-")
		// if len(titleAr) != 2 {
		// 	Logger.Errorf("文件名格式不对: %s", title)
		// 	return nil
		// }
		// localArtist := strings.TrimSpace(titleAr[0])
		// localSongName := strings.TrimSpace(titleAr[1])
		//获取元数据
		// localSongName, localArtist, _, err := GetAudioMetadata(path)
		metadata, err := GetAudioMetadata(path)
		localArtist := metadata.Format.Tags.Artist
		localSongName := metadata.Format.Tags.Title
		//---------------------------------------------------------------------
		// 获取歌词网歌词内容
		lyricContent := ""

		switch lyricPlatform {
		case Platform_lyrics_163:
			//获取网易云音乐的歌词
			lyricContent, err = GetLyric163(localArtist, localSongName)
			if err != nil {
				Logger.Errorf("获取歌词失败 path:%s: ,err:%v", path, err)
				err = os.Rename(path, lyricNoneDir+"/"+info.Name())
				if err != nil {
					Logger.Errorf("移动文件到目录出错:%v", err)
					return nil
				}
				return nil
			}

		case Platform_lyrics_QQ:
			// lyricContent, err = GetLyricsByQQ(localArtist, localSongName)
			qqSongInfo, err := GetSongInfoByQQ(localArtist, localSongName)
			if err != nil {
				Logger.Errorf("GetLyricsByQQ,path:%s,err:%v", path, err)
				os.Rename(path, lyricNoneDir+"/"+info.Name())
				return nil
			}
			lyricContent = qqSongInfo.Lyrics
		case Platform_lyrics_geciwang:
			lyricContent, err = GetLyricContent(localArtist, localSongName)
			if err != nil {
				Logger.Errorf("获取歌词失败 %s: %v", path, err)
				os.Rename(path, lyricNoneDir+"/"+info.Name())
				return nil
			}
		}
		if strings.Trim(lyricContent, " ") == "" {
			Logger.Error("歌词内容为空")
			os.Rename(path, lyricNoneDir+"/"+info.Name())
			return nil
		}
		// Logger.Info("歌词内容:", lyricContent)
		// 嵌入歌词到 flac 文件
		js, err := ReadFlacMetaData(path)
		if err != nil {
			Logger.Errorf("读取flac tag属性出错%s: %v", path, err)
			return nil
		}
		lyrics := js.Get("format").Get("tags").Get("LYRICS").MustString()

		if strings.TrimSpace(lyrics) != "" && !forceWrite {
			Logger.Info("已存在歌詞，無需寫入")
			return nil
		} else {
			// oldTags["LYRICS"] = []string{lyricContent}
			// 直接寫入（會覆蓋原有同名 field）
			err = WriteFlacLyrics(path, lyricContent)
			if err != nil {
				Logger.Errorf("写入歌词失败,歌名:%s,err: %v\n", localSongName, err)
				return nil
			}
			err := os.Rename(path, lyricDir+"/"+info.Name())
			if err != nil {
				Logger.Errorf("移动/重命名失败: %v\n", err)
				return nil
			}
			Logger.Info("嵌入歌词成功:", info.Name())
		}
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

func CheckLyricFromFlac(flacDir, lyricDir, lyricNoneDir string) error {
	EnsureDir([]string{lyricDir, lyricNoneDir})
	fmt.Printf("开始批量修改目录：%s\n", flacDir)
	count := 0
	err := filepath.Walk(flacDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))
		if !IsAudioFile(ext) {
			return nil
		}
		//---------------------------------------------------------------------
		// title := strings.TrimSuffix(filepath.Base(info.Name()), filepath.Ext(info.Name()))
		// titleAr := strings.Split(title, "-")
		// if len(titleAr) != 2 {
		// 	Logger.Errorf("文件名格式不对: %s", title)
		// 	return nil
		// }
		// localArtist := strings.TrimSpace(titleAr[0])
		// localSongName := strings.TrimSpace(titleAr[1])
		//获取元数据
		js, err := ReadFlacMetaData(path)
		if err != nil {
			return nil
		}
		lyrics := js.Get("format").Get("tags").Get("lyrics").MustString()
		if strings.TrimSpace(lyrics) == "" {
			err := os.Rename(path, lyricNoneDir+"/"+info.Name())
			if err != nil {
				Logger.Errorf("移动/重命名失败: %v\n", err)
				return nil
			}
		} else {
			err := os.Rename(path, lyricDir+"/"+info.Name())
			if err != nil {
				Logger.Errorf("移动/重命名失败: %v\n", err)
				return nil
			}
		}
		//---------------------------------------------------------------------
		// 获取歌词网歌词内容
		// lyricContent := ""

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

func EmbedLyricSimple(inputDir string) error {
	fmt.Printf("开始批量修改目录：%s\n", inputDir)
	count := 0
	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		ext := strings.ToLower(filepath.Ext(path))

		if ext != ".flac" {
			return nil
		}

		lyricFile := GetLyricPath(path)
		if lyricFile == "" {
			Logger.Errorf("没有歌词文件 %s", lyricFile)
			return nil
		}
		err = WriteFlacLyrics(path, lyricFile)
		if err != nil {
			return nil
		}
		os.Remove(lyricFile)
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

func WriteFlacLyrics(inputFile, lyricFile string) error {
	lyrics, err := os.ReadFile(lyricFile)
	if err != nil {
		return err
	}
	// 写 metadata（无损拷贝）
	tempOut := inputFile + ".tmp.flac"
	defer os.Remove(tempOut) // 万一 rename 后还留着 tmp，可删

	err = ffmpeg.Input(inputFile).
		Output(tempOut,
			ffmpeg.KwArgs{
				"c": "copy",
				"metadata": []string{
					fmt.Sprintf("LYRICS=%s", lyrics),
				},
			}).OverWriteOutput().ErrorToStdOut().SetFfmpegPath(global.FFmpegPath).Run()
	if err != nil {
		Logger.Errorf("ffmpeg.Input,err:%v", err)
		return err
	}

	// 成功后再替换原文件
	if err := os.Rename(tempOut, inputFile); err != nil {
		fmt.Println("替换原文件失败:", err)
		return err
	}
	Logger.Infof("已经嵌入歌词:%s", inputFile)
	return nil
}

func EmbedFileSrtToMP4(inputFile, subtitleFile string) error {
	// 写 metadata（无损拷贝）
	ext := strings.ToLower(filepath.Ext(inputFile))
	tempOut := inputFile + ".tmp" + ext
	subtitleFileExt := strings.ToLower(filepath.Ext(subtitleFile))
	args := ffmpeg.KwArgs{}
	switch subtitleFileExt {
	case ".srt":
		args = ffmpeg.KwArgs{
			"c":   "copy",
			"c:s": "mov_text",
			// 可選：設定語言（中文常用 chi / zho）
			"metadata:s:s:0": "language=chi",
		}
	case ".ass":

	}
	err := ffmpeg.Output(
		[]*ffmpeg.Stream{
			ffmpeg.Input(inputFile),
			ffmpeg.Input(subtitleFile),
		},
		tempOut,
		args,
		// ffmpeg.KwArgs{
		// 	"c":   "copy",
		// 	"c:s": "mov_text",
		// 	// 可選：設定語言（中文常用 chi / zho）
		// 	"metadata:s:s:0": "language=chi",
		// },
	).OverWriteOutput().ErrorToStdOut().SetFfmpegPath(global.FFmpegPath).Run()

	if err != nil {
		Logger.Errorf("ffmpeg.Input,err:%v", err)
		return err
	}

	// 成功后再替换原文件
	if err := os.Rename(tempOut, inputFile); err != nil {
		fmt.Println("替换原文件失败:", err)
		return err
	}
	os.Remove(tempOut) // 万一 rename 后还留着 tmp，可删
	Logger.Infof("已经嵌入歌词:%s", inputFile)
	return nil
}

/*
	ffmpeg -i "/Users/hlj/tmp/aaa_doc/STARS-174.mkv" \
	       -i "/Users/hlj/tmp/aaa_doc/STARS-174-zh-CN.srt" \
	       -c copy \
		   -c:s srt \
	        -metadata:s:s:0 language="中文字幕" \
	       "/Users/hlj/tmp/aaa_doc/STARS-174_out.mkv" -y
*/
func EmbedSubtitleToMkv(inputFile, subtitleFile string) error {
	// 写 metadata（无损拷贝）

	ext := strings.ToLower(filepath.Ext(inputFile))
	tempOut := inputFile + ".tmp" + ext

	subtitleFileExt := strings.ToLower(filepath.Ext(subtitleFile))

	args := ffmpeg.KwArgs{}
	switch subtitleFileExt {
	case ".srt":
		args = ffmpeg.KwArgs{
			"c":   "copy",
			"c:s": "srt",
			// 可選：設定語言（中文常用 chi / zho）
			"metadata:s:s:0": "language=中文字幕",
		}
	// ffmpeg -i "input.mkv" -i "input.ass" -c copy -c:s copy "out.mkv"
	case ".ass":
		args = ffmpeg.KwArgs{
			"c":   "copy",
			"c:s": "copy",
			// 可選：設定語言（中文常用 chi / zho）
			"metadata:s:s:0": "language=中文字幕",
		}
	}

	err := ffmpeg.Output(
		[]*ffmpeg.Stream{
			ffmpeg.Input(inputFile),
			ffmpeg.Input(subtitleFile),
		},
		tempOut,
		args,
	).OverWriteOutput().ErrorToStdOut().SetFfmpegPath(global.FFmpegPath).Run()

	if err != nil {
		Logger.Errorf("ffmpeg.Input,err:%v", err)
		return err
	}

	// 成功后再替换原文件
	if err := os.Rename(tempOut, inputFile); err != nil {
		fmt.Println("替换原文件失败:", err)
		return err
	}
	os.Remove(tempOut) // 万一 rename 后还留着 tmp，可删
	Logger.Infof("已经嵌入歌词:%s", inputFile)
	return nil
}

func WriteFlacTitleAndArtist(inputFile string, songInfo *QQSongInfo) error {
	// 写 metadata（无损拷贝）

	ext := strings.ToLower(filepath.Ext(inputFile))

	tempOut := inputFile + ".tmp" + ext

	if songInfo == nil {
		return errors.New("songInfo is nil")
	}

	metadata := []string{}
	if songInfo.Title != "" {
		metadata = append(metadata, fmt.Sprintf("TITLE=%s", songInfo.Title))
	}
	if songInfo.Artist != "" {
		metadata = append(metadata, fmt.Sprintf("artist=%s", songInfo.Artist))
	}
	if songInfo.AlbumName != "" {
		metadata = append(metadata, fmt.Sprintf("album=%s", songInfo.AlbumName))
	}

	if songInfo.Lyrics != "" {
		metadata = append(metadata, fmt.Sprintf("LYRICS=%s", songInfo.Lyrics))
	}

	err := ffmpeg.Input(inputFile).
		Output(tempOut,
			ffmpeg.KwArgs{
				"c":        "copy",   // 无损
				"metadata": metadata, // FLAC / 通用首选
				// 或用 "lyrics": lyrics,  // MP3 / M4A 更常用
				// "metadata": fmt.Sprintf("lyrics-eng=%s", lyrics), // 带语言版本
			}).OverWriteOutput().SetFfmpegPath(global.FFmpegPath).Run()
	if err != nil {
		fmt.Println("err:", err)
		return err
	}

	// 成功后再替换原文件
	if err := os.Rename(tempOut, inputFile); err != nil {
		fmt.Println("替换原文件失败:", err)
		return err
	}
	os.Remove(tempOut) // 万一 rename 后还留着 tmp，可删
	fmt.Println("已生成 output.flac，metadata 已修改")
	Logger.Infof("已经嵌入歌名和歌手:%s", inputFile)
	return nil
}

func ExportLyricFromFlac(flacDir, lyricDir string) error {
	EnsureDir([]string{lyricDir})
	fmt.Printf("开始批量修改目录：%s\n", flacDir)
	count := 0
	err := filepath.Walk(flacDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			Logger.Errorf("访问路径失败 %s: %v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}
		newPath := filepath.Dir(path)
		Logger.Infof("目录:%s,正在执行:%s", newPath, info.Name())

		js, err := ReadFlacMetaData(path)
		if err != nil {
			return nil
		}
		title := js.Get("format").Get("tags").Get("title").MustString()

		artist := js.Get("format").Get("tags").Get("artist").MustString()

		lyrics := js.Get("format").Get("tags").Get("lyrics").MustString()

		if lyrics == "" {
			Logger.Errorf("歌名:%s,歌词内容为空", title)
			os.Rename(path, "/Users/hlj/Downloads/学习资料/0.7音乐/无损单曲2_lyric_none/"+info.Name())
			return nil
		}
		if title == "" && artist == "" {
			os.Rename(path, "/Users/hlj/Downloads/学习资料/0.7音乐/无损单曲2_lyric_none/"+info.Name())
			Logger.Errorf("无法获取歌名和演唱者:%s", path)
			return nil
		}
		fileName := fmt.Sprintf("%s - %s.lrc", artist, title)
		filePath := fmt.Sprintf("%s/%s", lyricDir, fileName)
		os.WriteFile(filePath, []byte(lyrics), 0644)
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

func ModifyFlacMetadata(meteData *Metadata) error {
	Logger.Error("global.FFmpegPath.....", global.FFmpegPath)
	// 写 metadata（无损拷贝）
	ext := strings.ToLower(filepath.Ext(meteData.InputFlac))
	// 建立臨時的 concat list 檔（ffmpeg-go 沒有直接內建 concat demuxer list，但可以用這個方式繞）
	f, err := os.CreateTemp(os.TempDir(), "wails-concat-list-*"+ext)
	if err != nil {
		Logger.Error("建立 list 檔失敗:", err)
		return err
	}
	tempFilePath := f.Name()
	defer f.Close()
	defer os.Remove(tempFilePath) // 執行完自動刪除

	streams := []*ffmpeg.Stream{
		ffmpeg.Input(meteData.InputFlac),
	}
	args := []ffmpeg.KwArgs{
		{"c": "copy"}, // 音頻直接 copy（無損）
	}

	metadata := []string{}
	//嵌入歌手
	if meteData.Artists != "" {
		metadata = append(metadata, fmt.Sprintf("artist=%s", meteData.Artists))
	}
	//嵌入专辑
	if meteData.Album != "" {
		metadata = append(metadata, fmt.Sprintf("album=%s", meteData.Album))
	}
	//嵌入歌名
	if meteData.SongName != "" {
		metadata = append(metadata, fmt.Sprintf("title=%s", meteData.SongName))
	}
	// 嵌入歌词
	if meteData.Lyric != "" {
		metadata = append(metadata, fmt.Sprintf("lyrics=%s", meteData.Lyric))
	}
	// 发行时间
	if meteData.Date != "" {
		metadata = append(metadata, fmt.Sprintf("DATE=%s", meteData.Date))
	}
	if len(metadata) > 0 {
		args = append(args, ffmpeg.KwArgs{"metadata": metadata})
	}

	//嵌入封面
	if meteData.InputCover != "" {
		streams = append(streams, ffmpeg.Input(meteData.InputCover))
		args = append(args, ffmpeg.KwArgs{"map_metadata": "0"})             // 保留原 metadata
		args = append(args, ffmpeg.KwArgs{"map": "0:a"})                    // 音頻來自第一個輸入
		args = append(args, ffmpeg.KwArgs{"map": "1:v"})                    // 圖片來自第二個輸入
		args = append(args, ffmpeg.KwArgs{"disposition:v": "attached_pic"}) // 關鍵：標記為 attached picture
		args = append(args, ffmpeg.KwArgs{"metadata:s:v": []string{
			`title="Album cover"`,     // 圖片 metadata
			`comment="Cover (front)"`, // 圖片來自第二個輸入
			`mimetype=image/jpeg`,     // 明確 MIME type（避免猜測失敗）
		}})
		// args = append(args, ffmpeg.KwArgs{"metadata:s:v": "mimetype=image/jpeg"})   // 明確 MIME type（避免猜測失敗）
	}
	err = ffmpeg.Output(streams, tempFilePath, args...).OverWriteOutput().ErrorToStdOut().SetFfmpegPath(global.FFmpegPath).Run()
	if err != nil {
		return err
	}

	// 成功后再替换原文件
	if err := os.Rename(tempFilePath, meteData.InputFlac); err != nil {
		fmt.Println("替换原文件失败:", err)
		return err
	}
	Logger.Infof("已经嵌入歌名和歌手:%s", meteData.InputFlac)
	return nil
}
