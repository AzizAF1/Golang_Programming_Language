package main

import (
	"fmt"
	"time"
)

//concurrency
// what is concurrency
// multiple threads at the same time
// at parallel time
// sequential

// goroutine
// function that prints message
func printMsg(text string) {
	for i := 0; i < 5; i++ {
		fmt.Println(text)
		time.Sleep(time.Second)
	}
}

func main() {
	//printMsg("hello")
	//printMsg("how are you")
	/* hello
	hello
	hello
	hello
	hello
	how are you
	how are you
	how are you
	how are you
	how are you
	*/
	// now we want it to happen at the sme time
	// multi threading using golang

	go printMsg("goroutine 1")
	go printMsg("goroutine2")

}
