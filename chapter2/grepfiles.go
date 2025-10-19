package chapter2

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func GrepFiles() {
	searchString := os.Args[1]
	filenames := os.Args[2:]

	for _, filename := range filenames {
		go grepSearchString(filename, searchString)
	}
	time.Sleep(2 * time.Second)
}

func grepSearchString(filename, searchString string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", filename, err)
	}

	stringData := string(data)

	if contains := strings.Contains(stringData, searchString); contains {
		fmt.Printf("File %s contains a match\n", filename)
	} else {
		fmt.Printf("File %s does not contain a match\n", filename)
	}
}