package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"mytools/global"

	"github.com/bitly/go-simplejson"
)

func IsVideoFile(filePath string) bool {
	data, err := GetMetaData(filePath)
	if err != nil {
		return false
	}
	return strings.Contains(data.String(), `"video"`)
}

func GetMetaData(filePath string) (bytes.Buffer, error) {
	cmd := exec.Command(global.FFprobePath, filePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		Logger.Errorf("ffprobe 執行失敗: %v\nstderr: %s", err, stderr.String())
		return stdout, err
	}
	return stdout, err
}

func ReadFlacMetaData(filePath string) (*simplejson.Json, error) {
	stdout, err := GetMetaData(filePath)
	if err != nil {
		return nil, err
	}
	// 如果想解析成 struct（可選）
	var probeData map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &probeData); err != nil {
		Logger.Errorf("JSON 解析失敗: %v", err)
		return nil, err
	}

	// 转换 key
	lowerM, err := LowercaseJSONKeys(stdout.String())
	if err != nil {
		return nil, err
	}
	return simplejson.NewJson([]byte(lowerM))
}

/*
		{
	    "format": {
	        "bit_rate": "918678",
	        "duration": "220.366122",
	        "filename": "/Users/hlj/tmp/aaa_doc/阿悠悠 - 悠殇叹.flac",
	        "format_long_name": "raw FLAC",
	        "format_name": "flac",
	        "nb_programs": 0,
	        "nb_stream_groups": 0,
	        "nb_streams": 3,
	        "probe_score": 100,
	        "size": "25305697",
	        "start_time": "0.000000",
	        "tags": {
	            "album": "悠殇叹",
	            "artist": "阿悠悠",
	            "comment": "酷我音乐",
	            "date": "2019-06-08",
	            "encodedby": "Pro Tools",
	            "encoder": "Lavf62.3.100",
	            "encoding": "Lavf58.29.100",
	            "lyrics": "[ti:悠殇叹]\n[ar:阿悠悠]\n[al:悠殇叹]\n[by: Jiangwe Leo QQLrc]\n[offset:0]\n[00:00.00]悠殇叹 - 阿悠悠\n[00:01.42]词：蓝乐\n[00:02.84]曲：蓝乐\n[00:04.26]编曲：周琦\n[00:05.68]录音：张栋\n[00:07.10]混音：刘城函\n[00:08.52]吉他：齐成刚\n[00:09.94]和声：姚斯婷\n[00:11.36]制作人：胜屿\n[00:12.79]夜已渐寒 灯火未燃\n[00:16.21]这思绪千百段\n[00:19.28]煮酒难欢 再饮一盏\n[00:22.26]又纠缠了眉间\n[00:24.92]那年断了琴弦 静静安放在窗边\n[00:31.36]醉了思念 染了红胭\n[00:37.72]落花漫天 秋月未圆\n[00:40.66]这夜色谁难眠\n[00:43.94]泪湿了眼 谁在留恋\n[00:46.80]那匆匆的华年\n[00:49.43]芳华又逢彼年 犹念那一眼初见\n[00:56.03]恍惚之间 人已走远\n[01:01.94]弹指间 又过了三年未见伊人还\n[01:07.96]旧亭前 许下的情话可成了云烟\n[01:14.13]转眼间 看春去秋来相思也枉然\n[01:20.30]我与谁 共闻这曲悠殇叹\n[01:51.47]落花漫天 秋月未圆\n[01:54.49]这夜色谁难眠\n[01:57.64]泪湿了眼 谁在留恋\n[02:00.61]那匆匆的华年\n[02:03.65]芳华又逢彼年 犹念那一眼初见\n[02:09.73]恍惚之间 人已走远\n[02:15.72]弹指间 又过了三年未见伊人还\n[02:21.74]旧亭前 许下的情话可成了云烟\n[02:27.96]转眼间 看春去秋来相思也枉然\n[02:34.04]我与谁 共闻这曲悠殇叹\n[02:49.39]弹指间 又过了三年未见伊人还\n[02:55.32]旧亭前 许下的情话可成了云烟\n[03:01.92]转眼间 看春去秋来相思也枉然\n[03:07.99]我与谁 共闻这曲悠殇叹\n[03:14.38]我与谁 共闻这曲悠殇叹",
	            "title": "悠殇叹"
	        }
	    },
	    "streams": [
	        {
	            "avg_frame_rate": "0/0",
	            "bits_per_raw_sample": "16",
	            "bits_per_sample": 0,
	            "channel_layout": "stereo",
	            "channels": 2,
	            "codec_long_name": "FLAC (Free Lossless Audio Codec)",
	            "codec_name": "flac",
	            "codec_tag": "0x0000",
	            "codec_tag_string": "[0][0][0][0]",
	            "codec_type": "audio",
	            "disposition": {
	                "attached_pic": 0,
	                "captions": 0,
	                "clean_effects": 0,
	                "comment": 0,
	                "default": 0,
	                "dependent": 0,
	                "descriptions": 0,
	                "dub": 0,
	                "forced": 0,
	                "hearing_impaired": 0,
	                "karaoke": 0,
	                "lyrics": 0,
	                "metadata": 0,
	                "multilayer": 0,
	                "non_diegetic": 0,
	                "original": 0,
	                "still_image": 0,
	                "timed_thumbnails": 0,
	                "visual_impaired": 0
	            },
	            "duration": "220.366122",
	            "duration_ts": 9718146,
	            "extradata_size": 34,
	            "index": 0,
	            "initial_padding": 0,
	            "r_frame_rate": "0/0",
	            "sample_fmt": "s16",
	            "sample_rate": "44100",
	            "start_pts": 0,
	            "start_time": "0.000000",
	            "time_base": "1/44100"
	        },
	        {
	            "avg_frame_rate": "0/0",
	            "bits_per_raw_sample": "8",
	            "chroma_location": "center",
	            "codec_long_name": "Motion JPEG",
	            "codec_name": "mjpeg",
	            "codec_tag": "0x0000",
	            "codec_tag_string": "[0][0][0][0]",
	            "codec_type": "video",
	            "coded_height": 800,
	            "coded_width": 800,
	            "color_range": "pc",
	            "color_space": "bt470bg",
	            "display_aspect_ratio": "1:1",
	            "disposition": {
	                "attached_pic": 1,
	                "captions": 0,
	                "clean_effects": 0,
	                "comment": 0,
	                "default": 0,
	                "dependent": 0,
	                "descriptions": 0,
	                "dub": 0,
	                "forced": 0,
	                "hearing_impaired": 0,
	                "karaoke": 0,
	                "lyrics": 0,
	                "metadata": 0,
	                "multilayer": 0,
	                "non_diegetic": 0,
	                "original": 0,
	                "still_image": 0,
	                "timed_thumbnails": 0,
	                "visual_impaired": 0
	            },
	            "duration": "220.366122",
	            "duration_ts": 19832951,
	            "has_b_frames": 0,
	            "height": 800,
	            "index": 1,
	            "level": -99,
	            "pix_fmt": "yuvj420p",
	            "profile": "Baseline",
	            "r_frame_rate": "90000/1",
	            "refs": 1,
	            "sample_aspect_ratio": "1:1",
	            "start_pts": 0,
	            "start_time": "0.000000",
	            "tags": {
	                "comment": "Other",
	                "title": "\"Album cover\""
	            },
	            "time_base": "1/90000",
	            "width": 800
	        },
	        {
	            "avg_frame_rate": "0/0",
	            "bits_per_raw_sample": "8",
	            "chroma_location": "center",
	            "codec_long_name": "Motion JPEG",
	            "codec_name": "mjpeg",
	            "codec_tag": "0x0000",
	            "codec_tag_string": "[0][0][0][0]",
	            "codec_type": "video",
	            "coded_height": 800,
	            "coded_width": 800,
	            "color_range": "pc",
	            "color_space": "bt470bg",
	            "display_aspect_ratio": "1:1",
	            "disposition": {
	                "attached_pic": 1,
	                "captions": 0,
	                "clean_effects": 0,
	                "comment": 0,
	                "default": 0,
	                "dependent": 0,
	                "descriptions": 0,
	                "dub": 0,
	                "forced": 0,
	                "hearing_impaired": 0,
	                "karaoke": 0,
	                "lyrics": 0,
	                "metadata": 0,
	                "multilayer": 0,
	                "non_diegetic": 0,
	                "original": 0,
	                "still_image": 0,
	                "timed_thumbnails": 0,
	                "visual_impaired": 0
	            },
	            "duration": "220.366122",
	            "duration_ts": 19832951,
	            "has_b_frames": 0,
	            "height": 800,
	            "index": 2,
	            "level": -99,
	            "pix_fmt": "yuvj420p",
	            "profile": "Baseline",
	            "r_frame_rate": "90000/1",
	            "refs": 1,
	            "sample_aspect_ratio": "1:1",
	            "start_pts": 0,
	            "start_time": "0.000000",
	            "tags": {
	                "comment": "Other",
	                "title": "\"Album cover\""
	            },
	            "time_base": "1/90000",
	            "width": 800
	        }
	    ]
	}
*/
func GetAudioMetadata(inputFile string) (*SongMetadata, error) {
	// 读取 metadata（用 ffprobe）
	js, err := ReadFlacMetaData(inputFile)
	if err != nil {
		return nil, err
	}
	bb, _ := js.MarshalJSON()
	fmt.Println("json.....", string(bb))

	info := &SongMetadata{}
	err = json.Unmarshal(bb, info)
	if err != nil {
		return nil, err
	}
	// durationStr := js.Get("format").Get("duration").MustString()
	// artist = js.Get("format").Get("tags").Get("artist").MustString()
	// title = js.Get("format").Get("tags").Get("title").MustString()
	// lyrics := js.Get("format").Get("tags").Get("lyrics").MustString()
	// dur, err = strconv.ParseFloat(durationStr, 64)
	// if err != nil {
	// 	fmt.Println("转换失败:", err)
	// 	return "", "", 0, err
	// }

	return info, nil
}
