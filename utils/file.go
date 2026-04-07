package utils

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"mytools/pkg/dff"
)

// rows为-1时返回全部数据
func ReadFile(fileName string, rows int) (content []string, err error) {
	ret := make([]string, 0)
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		ret = append(ret, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if rows == -1 {
		return ret, nil
	}
	if len(ret) <= rows {
		return ret, nil
	}
	return ret[len(ret)-rows:], nil
}
func WriteFile(fileName string, account []string) {
	file, err := os.OpenFile(fileName, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0666)
	if err != nil {
		fmt.Println("文件打开失败", err)
		return
	}
	//及时关闭file句柄
	defer file.Close()
	write := bufio.NewWriter(file)
	for _, user := range account {
		userLoginData := fmt.Sprintf("%s\r\n", user)
		write.WriteString(userLoginData)
	}
	//Flush将缓存的文件真正写入到文件中
	write.Flush()
}

func SearchRepetitionFile(inputDir, outputDir string, isRemoveDuplicate bool) error {
	EnsureDir([]string{outputDir})
	option := &dff.Option{
		Dirs: []string{inputDir},
		// MinNumOfFilesInFileGroup: 3,
		// MinFileSize:              10000000,
		SortBy: "total",
		Format: "json",
	}
	duplicateFileFinder := dff.NewDuplicateFileFinder(option)
	duplicateList, scanned, err := duplicateFileFinder.Find()
	if err != nil {
		fmt.Println(err)
		return err
	}
	if isRemoveDuplicate {
		for _, item := range duplicateList {
			if item.Count > 1 {
				fmt.Println("重复文件:", item.List)
				_, arr := ShortestString(item.List)
				for _, item := range arr {
					base := filepath.Base(item)
					//移动重复文件
					os.Rename(item, outputDir+"/"+base)
				}
			}
		}
	}
	fmt.Printf("查重完成,去重后有%v个,已经扫描:%v个\n", len(duplicateList), scanned)
	return nil
}
