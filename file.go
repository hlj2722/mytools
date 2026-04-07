package main

import (
	"mytools/utils"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) SearchRepetitionFile(inputDir, outputDir string, isRemoveDuplicate bool) {
	TaskKey := "remove_repetition_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "输入目录不能为空")
		return
	}
	if isRemoveDuplicate {
		if outputDir == "" {
			runtime.EventsEmit(a.ctx, TaskKey+":error", "输出目录不能为空")
			return
		}
	}

	go func() {
		err := utils.SearchRepetitionFile(inputDir, outputDir, isRemoveDuplicate)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
