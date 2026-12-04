// Package util
package util

import (
	"os"
)

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func LoadFileData(path string) string {
	data, err := os.ReadFile(path + "/input.txt")
	Check(err)
	return string(data)
}
