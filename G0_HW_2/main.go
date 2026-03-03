package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("hello")
	randomNumber := difficulty()

	var user_num int
	var i int
	for {
		fmt.Println("Угадайте число!")
		i++
		user_num = test_input()

		if user_num > randomNumber {
			fmt.Println("Слишком много!")
		} else if user_num < randomNumber {
			fmt.Println("Слишком мало!")
		} else {
			break
		}
	}

	fmt.Println("Поздравляем! Вы угадали число за", i, "попыток")

}

func difficulty() int {
	var random_number int

	fmt.Println("Какой уровень сложности : 1,2,3?")
	var num_diff int
	fmt.Scan(&num_diff)

	switch num_diff {
	case 1:
		random_number = rand.Intn(50) + 1
	case 2:
		random_number = rand.Intn(100) + 1
	case 3:
		random_number = rand.Intn(500) + 1
	}

	return random_number
}

func test_input() int {
	var num int
	for {
		_, err := fmt.Scan(&num)
		if err == nil {
			return num
		}
		fmt.Println("Введите корректное число!")
		fmt.Scanln()
	}
}
