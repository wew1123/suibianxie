package utils

import (
	"io"
	"log"
	"os"
)

func InitLog() {
	// logFile := "../log/log.txt"
	logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}

	// 2. 合并 stdout（控制台）和文件为一个 Writer
	multiWriter := io.MultiWriter(os.Stdout, logFile)

	// 3. 设置 log 输出到合并后的 Writer
	log.SetOutput(multiWriter)
}
