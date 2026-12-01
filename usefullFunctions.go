package llg

import (
	"io"
	"os"
	"strings"
)

var isDebug bool = false

func GetDebug() {
	if strings.ToLower(os.Getenv("DEBUG")) == "true" {
		isDebug = true
	}
}

func GetDebugPtr() *bool {
	return &isDebug
}

func MaxStringLength(source []string) int {
	var num string = ""
	var curSize int = 0
	var maxSize int = 0
	for i:=0;i<len(source);i++{
		num = source[i]
		curSize = len(num)
		if curSize > maxSize { maxSize = curSize }
	}
	return maxSize
}

func NextMultipleInt(source int, multiple int) int {
	var result int = multiple
	for true {
		if source <= result {
			break
		}
		result += multiple
	}
	return result
}

func HasPipe() bool {
	FileInfo, _ := os.Stdin.Stat()
	return FileInfo.Mode() & os.ModeCharDevice == 0
}

func GetPipe(ptr *string) bool {
	*ptr = ""
	if !HasPipe() { return false }
	bytes, _ := io.ReadAll(os.Stdin)
	*ptr = string(bytes)
	return true
}
