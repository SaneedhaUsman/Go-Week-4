// package main

// import "fmt"

// type Shape interface {
// 	Area() float64
// }

// type Measurable interface {
// 	Perimeter() float64
// }

// type Geometry interface {
// 	Shape
// 	Measurable
// }

// type Rectangle struct {
// 	Height float64
// 	Width  float64
// }

// func (r Rectangle) Area() float64 {

// 	return r.Height * r.Width

// }

// func (r Rectangle) Perimeter() float64 {

// 	return 2 * (r.Height + r.Width)

// }

// func DescribeShape(g Geometry) {

// 	fmt.Println("Area: ", g.Area())
// 	fmt.Println("Perimeter: ", g.Perimeter())

// }

// func main() {

// 	rect := Rectangle{
// 		Height: 3,
// 		Width:  4,
// 	}

// 	DescribeShape(rect)

// }

// __Example 2__
package main

import (
	"fmt"
	"math"
)

type error interface {
	Error() string
}

type CalculationError struct {
	msg string
}

func (ce CalculationError) Error() string {

	return ce.msg

}

func PerformCalculation(val float64) (float64, error) {
	if val < 0 {
		return 0, CalculationError{msg: "Invalid input"}
	}
	return math.Sqrt(val), nil

}

func main() {

	result, err := PerformCalculation(36)

	if err != nil {

		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("Result: ", result)

}
