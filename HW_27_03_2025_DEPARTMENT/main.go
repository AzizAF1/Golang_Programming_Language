package main

import (
	"fmt"
	"time"
)

// creating goroutine to test
func sayhello() {
	fmt.Println("aziz")
}

//func countTo10(sum *int, N int) {
//}

func main() {
	go sayhello()
	time.Sleep(1 * time.Second)
	fmt.Println("hello")
}
