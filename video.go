package main

import (
	"fmt"

	"mytools/utils"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) DownloadVideo(title, videoAddress, outputVideoDir string) {
	// 同时推给前端
	LogToFrontend(a.ctx, "info", "下载视频任务开始执行")
	TaskKey := "download_video_task"
	if outputVideoDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	//发送任务正在执行中
	// runtime.EventsEmit(a.ctx, TaskKey+":downloading")
	go func() {
		// runtime.EventsEmit(a.ctx, TaskKey+":completed")
		// runtime.EventsEmit(a.ctx, TaskKey+":downloading")

		err := utils.SimpleDownloadVideo(title, videoAddress, outputVideoDir)
		if err != nil {
			LogToFrontend(a.ctx, "error", fmt.Sprintf("下载视频[%s]任务错误:%s"+err.Error(), title, err))
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			LogToFrontend(a.ctx, "info", fmt.Sprintf("下载视频[%s]任务成功:%v", title, err))
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

func (a *App) DownloadM3U8(outputVideoDir string) {
	TaskKey := "download_m3u8_task"
	if outputVideoDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.SimpleDownloadM3U8Video(outputVideoDir, "video_m3u8.txt")
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

func (a *App) DownloadMP4(outputVideoDir string) {
	TaskKey := "download_mp4_task"
	if outputVideoDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.SimpleDownloadMp4Video(outputVideoDir, "video_mp4.txt")
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

// 嵌入src字幕文件到mp4中
func (a *App) EmbedFileSrtToVideo(inputDir string) {
	TaskKey := "embed_src_mp4_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "音频文件不能为空")
		return
	}
	go func() {
		err := utils.EmbedFileSrtToVideo(inputDir)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
func (a *App) VideoConvert(inputDir, ext string, isDel bool) {
	TaskKey := "video_convert_task"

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
		// switch ext {
		// case ".avi.mp4":
		// 	// err = utils.AviToMP4(inputDir, isDel)

		// case ".rmvb.mp4":
		// 	err = utils.VideoToMP4(inputDir, ".rmvb", isDel)
		// case ".rm.mp4":
		// 	err = utils.VideoToMP4(inputDir, ".rm", isDel)
		// case ".wmv.mp4":
		// 	err = utils.VideoToMP4(inputDir, ".wmv", isDel)
		// case ".mpg.mp4":
		// 	err = utils.VideoToMP4(inputDir, ".mpg", isDel)
		// case ".mov.mp4":
		// 	err = utils.VideoToMP4(inputDir, ".mov", isDel)
		// default:
		// 	msg := fmt.Sprintf("无法进行%s", ext)
		// 	runtime.EventsEmit(a.ctx, TaskKey+":error", msg)
		// }
		err = utils.VideoToMP4(inputDir, ext, isDel)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}

// ffmpeg -i "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Gone.too.soon].MV.(VOB).vob" -c:v libx264 -crf 20 -preset slow -c:a aac  -b:a 128k "/Users/hlj/tmp/aaa_doc/Michael.Jackson.-.[Gone.too.soon].MV.(VOB).mp4"
