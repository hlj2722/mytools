package main

import (
	"mytools/utils"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) RenameFilename(inputDir, oldName, newName string) {
	TaskKey := "rename_filename_task"
	if inputDir == "" {
		runtime.EventsEmit(a.ctx, TaskKey+":error", "目录不能为空")
		return
	}
	go func() {
		err := utils.RenameFilename(inputDir, oldName, newName)
		if err != nil {
			runtime.EventsEmit(a.ctx, TaskKey+":error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, TaskKey+":completed")
		}
	}()
}
