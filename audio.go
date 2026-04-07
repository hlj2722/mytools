package main

import (
	"fmt"

	"mytools/utils"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) EmbedFileLyric(inputDir string) {
	TaskKey := "file_embed_lyric_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.EmbedLyricSimple(inputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
func (a *App) CheckLyricFromFlac(flacDir, lyricDir, lyricNoneDir string) {
	TaskKey := "check_embed_lyric_task"
	if flacDir == "" || lyricDir == "" || lyricNoneDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.CheckLyricFromFlac(flacDir, lyricDir, lyricNoneDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

func (a *App) ExportLyricFromFlac(flacDir, lyricDir string) {
	TaskKey := "export_lyric_task"
	if flacDir == "" || lyricDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.ExportLyricFromFlac(flacDir, lyricDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

// 通过元数据修改文件名 格式:歌手 - 歌曲.flac
func (a *App) ModifyFilenameByMetadata(inputDir string) {
	TaskKey := "modify_filename_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.ModifyFilenameByMetadata(inputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

func (a *App) EmbedLyric(flacDir, lyricDir, lyricNoneDir string, lyricPlatform int8, forceWrite bool) {
	TaskKey := "embed_lyric_task"

	if flacDir == "" || lyricDir == "" || lyricNoneDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	fmt.Println(flacDir, lyricDir, lyricNoneDir, lyricPlatform, forceWrite)

	go func() {
		err := utils.EmbedLyricToFlac(flacDir, lyricDir, lyricNoneDir, lyricPlatform, forceWrite)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+"embed_lyric_task:error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+"embed_lyric_task:completed")
		}
	}()
}

// 分割音频
func (a *App) SplitAudio(inputDir, ext string) {
	fmt.Println("SplitAudio..........", inputDir)
	runtime.LogError(a.ctx, "分割音频...........................")
	TaskKey := "split_audio_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	if ext == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "扩展名不能为空")
		return
	}
	go func() {
		err := utils.DivWav2Flac(inputDir, ext)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()

}
func (a *App) MerageAudio(outputFileName, ext, inputDir, outputDir string) {
	TaskKey := "merage_audio_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.MergeAudio(outputFileName, ext, inputDir, outputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

func (a *App) WavConvertToFlac(inputDir, outputDir string) {
	TaskKey := "merage_audio_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.WavToFlac(inputDir, outputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
func (a *App) AudioConvert(inputDir, outputDir, ext string) {
	TaskKey := "audio_convert_task"

	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	if ext == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "格式不能为空")
		return
	}
	go func() {
		// .wav.flac
		var err error
		switch ext {
		case ".wav.flac":
			err = utils.WavToFlac(inputDir, outputDir)
		case ".flac.wav":
			err = utils.FlacToWav(inputDir, outputDir)
		case ".ape.flac":
			err = utils.ApeToFlac(inputDir, outputDir)
		case ".ape.wav":
			err = utils.ApeToWav(inputDir, outputDir)
		default:
			msg := fmt.Sprintf("无法进行%s", ext)
			runtime.EventsEmit(a.ctx, TaskKey+":error", msg)
		}
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

func (a *App) ModifyMetadata(inputDir string) {
	TaskKey := "modify_metadata_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.ModifyMetadata(inputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
func (a *App) ModifyOnlineMetadata(inputDir string) {
	TaskKey := "modify_online_metadata_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.ModifyOnlineMetadata(inputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
