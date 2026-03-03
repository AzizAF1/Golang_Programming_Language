package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}

	// Using third-index slicing
	s2 := s[1:3:4] // Creates a new slice from index 1 to 2 (exclusive), with a max capacity of 4

	fmt.Println(s2)      // Output: [2 3]
	fmt.Println(len(s2)) // Output: 2 (length from index 1 to 3)
	fmt.Println(cap(s2)) // Output: 3 (from index 1 to max 4)
	// s2[low:high:max]
	/*
	   low → Start index (inclusive)
	   high → End index (exclusive)
	   max → Maximum capacity limit
	*/
	//s1 := "hello"
	//s2 := 'hello'

	//var s3 string
	// empty string

	//s4 := ""
	//s4 += ""

	var word string = "word"
	var hello = "hello"
	hello += word
	fmt.Println(hello)
	fmt.Println(word)
	//fmt.Println(hello > word)

	so := "世界"
	fmt.Println(so[0:1])

	runes := []rune("世界")
	fmt.Println(string(runes[0:1])) // Output: "世"

}
