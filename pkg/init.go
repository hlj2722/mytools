package pkg

import (
	"io/fs"

	"mytools/global"
	"mytools/utils"
)

func InitBin(binFS fs.FS) {
	var err error
	global.FFmpegPath, err = ExtractFFmpeg(binFS)
	if err != nil {
		utils.Logger.Errorf("Error extracting FFmpeg: %v\n", err)
		return
	}

	global.FFprobePath, err = ExtractFFprobe(binFS)
	if err != nil {
		utils.Logger.Errorf("Error extracting FFmpeg: %v\n", err)
		return
	}

}
