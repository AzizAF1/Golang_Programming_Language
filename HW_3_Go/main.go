package main

import "fmt"

// package-level declaration
// seen by all files of same package
type Celsius float64
type Kelvin float64

func CelsiusToKelvin(C Celsius) Kelvin {
	return Kelvin(C + 273.15)
}

// Celsius(t) and Fahrenheit(t) are conversions, not function calls.
// They don’t change the value or represent ation in any way, but the y make the change of meaning explicit.

func KelvinToCelsius(K Kelvin) Celsius {
	return Celsius(K - 273.15)
}

func SwapTemperatures(p1 *Celsius, p2 *Kelvin) {
	temp := *p1
	*p1 = KelvinToCelsius(*p2)
	*p2 = CelsiusToKelvin(temp)

}

func main() {
	var T1 Celsius
	T1 = 50
	p1 := &T1
	fmt.Println(*p1)
	*p1 = 60
	fmt.Println(T1)

	var T2 Kelvin
	T2 = 15
	p2 := &T2
	fmt.Println(*p2)
	*p2 = 10
	fmt.Println(T2)

	fmt.Println(T1, " ", T2)
	SwapTemperatures(p1, p2)
	fmt.Println(T1, " ", T2)
}
