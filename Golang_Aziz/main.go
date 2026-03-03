package main

import (
	"fmt"
	"reflect"
)

func main() {
	//if_else
	//if Initstatement
	fmt.Println("hello")
	//first()
	//fmt.Println()
	//second()
}

func first() {
	fmt.Println("Aziz")
	var a int = 14
	var b float64 = 3.14
	var c = "Hello, Aziz"
	var d bool = true
	// func Printf(format string, a ...interface{}) (n int, err error)
	fmt.Printf(" varibele a : value = %d and type = %s\n", a, reflect.TypeOf(a))
	fmt.Printf(" varibele b : value = %f and type = %s\n", b, reflect.TypeOf(b))
	fmt.Printf(" varibele c : value = %s and type = %s\n", c, reflect.TypeOf(c))
	fmt.Printf(" varibele d : value = %t and type = %s\n", d, reflect.TypeOf(d))
	// %v used for default formatting
	// %b for binary representation
}

func second() {
	a := 14
	b := 3.14
	c := "Hello, Aziz"
	d := true
	fmt.Printf(" varibele a : value = %d and type = %s\n", a, reflect.TypeOf(a))
	fmt.Printf(" varibele b : value = %f and type = %s\n", b, reflect.TypeOf(b))
	fmt.Printf(" varibele c : value = %s and type = %s\n", c, reflect.TypeOf(c))
	fmt.Printf(" varibele d : value = %t and type = %s\n", d, reflect.TypeOf(d))
}

//Operators in Golang :
//ariphmetic boolean
//in work are not really used but basics
//How to write documentation and tests
// + adding - * multiplication / division % residue
// operator & (and) there is &^
// operator or "shalta"
// >>   << not used in work
