package chapter3

import (
	"fmt"
	"time"
)

func Example1() {
	var count int = 1
	go countdown(&count)

	for count > 0 {
		time.Sleep(500 * time.Millisecond)
		fmt.Println(count)
	}
}

func countdown(seconds *int) {
	for *seconds > 0 {
		time.Sleep(1 * time.Second)
		*seconds -= 1
	}
}