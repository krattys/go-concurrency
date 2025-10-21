package examples

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const allLetters = "abcdefghijklmnopqrstuvwxyz"

// an exmaple of race condition
// this is not the correct code
func countLetters(url string, frequency []int) {
	resp, err := http.Get(url)
	if err != nil {
		panic("Error fetching URL: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic("Server running error status code: " + resp.Status)
	}
	body, _ := io.ReadAll(resp.Body)
	for _, b := range body {
		ch := strings.ToLower(string(b))
		chInd := strings.Index(allLetters, ch)
		if chInd >= 0 {
			frequency[chInd]++
		}
	}
	fmt.Println("Completed:", url)
}

func Example2() {
	frequency := make([]int, 26)
	for i := 1000; i <= 1050; i++ {
		url := fmt.Sprintf("https://rfc-editor.org/rfc/rfc%d.txt", i)
		go countLetters(url, frequency)
	}
	time.Sleep(10 * time.Second)

	for i, ch := range allLetters {
		fmt.Printf("%c - %d\n", ch, frequency[i])
	}
}