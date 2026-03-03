// Package task1 предоставляет реализацию геометрических фигур и вычисление их площади.
package task1

import (
	"fmt"
)

// Shape представляет фигуру, способную вычислять свою площадь.
type Shape interface {
	// Area вычисляет и возвращает площадь фигуры.
	Area() float64
}

// Circle представляет круг с заданным радиусом.
type Circle struct {
	// Radius — радиус круга.
	Radius float64
}

// Area вычисляет площадь круга по формуле π * r^2.
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

// Rectangle представляет прямоугольник с заданными шириной и высотой.
type Rectangle struct {
	// Width — ширина прямоугольника.
	Width float64
	// Height — высота прямоугольника.
	Height float64
}

// Area вычисляет площадь прямоугольника по формуле width * height.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// PrintArea выводит в стандартный вывод площадь фигуры.
func PrintArea(s Shape) {
	fmt.Printf("Площадь: %f\n", s.Area())
}
