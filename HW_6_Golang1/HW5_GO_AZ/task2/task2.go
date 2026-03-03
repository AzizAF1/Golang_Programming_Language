// Package task2 предоставляет функцию для обработки значений разных типов.
package task2

import (
	"fmt"
	"strings"
)

// ProcessValue обрабатывает значение в зависимости от его типа.
// Для строки выводит значение в верхнем регистре.
// Для числовых типов (int, float...) выводит значение, умноженное на 2.
// Для остальных типов выводит сообщение "Неизвестный тип".
func ProcessValue(v interface{}) {
	switch val := v.(type) {
	case string:
		fmt.Println(strings.ToUpper(val))
	case int:
		fmt.Println(val * 2)
	case int8:
		fmt.Println(val * 2)
	case int16:
		fmt.Println(val * 2)
	case int32:
		fmt.Println(val * 2)
	case int64:
		fmt.Println(val * 2)
	case uint:
		fmt.Println(val * 2)
	case uint8:
		fmt.Println(val * 2)
	case uint16:
		fmt.Println(val * 2)
	case uint32:
		fmt.Println(val * 2)
	case uint64:
		fmt.Println(val * 2)
	case float32:
		fmt.Println(val * 2)
	case float64:
		fmt.Println(val * 2)
	default:
		fmt.Println("Неизвестный тип")
	}
}
