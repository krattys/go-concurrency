package chapter2

import (
	"fmt"
	"os"
	"time"
)

func CatFiles() {
	filenames := os.Args[1:]
	fmt.Printf("Read start: %v\n", time.Now().Format(time.DateTime))
	for _, filename := range filenames {
		go readFileContents(filename)
	}
	time.Sleep(2 * time.Second)
	fmt.Printf("Read end: %v\n", time.Now().Format(time.DateTime))
}

func readFileContents(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", filename, err)
		return
	}
	fmt.Printf("Contents of %s:\n%s\n", filename, data)
}