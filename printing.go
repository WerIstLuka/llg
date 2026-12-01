package llg

import (
	"fmt"
	"os"
)

func PrintDebug(v ...any) {
	if isDebug {
		fmt.Fprint(os.Stderr, "[DEBUG] ")
		fmt.Fprintln(os.Stderr, v...)
	}
}
func PrintError(v ...any) {
	fmt.Fprint(os.Stderr, "[ERROR] ")
	fmt.Fprintln(os.Stderr, v...)
	os.Exit(1)
}
