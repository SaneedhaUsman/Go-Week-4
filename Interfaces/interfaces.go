// package main

// import "fmt"

// type Shape interface {
// 	Area() float64
// }

// type Rectangle struct {
// 	Width float64

// 	Height float64
// }

// type Circle struct {
// 	Radius float64
// }

// func (r Rectangle) Area() float64 {

// 	return r.Width * r.Height

// }

// func (c Circle) Area() float64 {
// 	return 3.14 * c.Radius * c.Radius

// }

// func printArea(s Shape) {

// 	fmt.Println("Area: ", s.Area())

// }

// func main() {

// 	rect :=

// 		Rectangle{
// 			Width:  4,
// 			Height: 6,
// 		}
// 	c := Circle{
// 		Radius: 2,
// 	}

// 	printArea(rect)
// 	printArea(c)

// }

//__Interface with Multiple Methods__

// package main

// import "fmt"

// type Animal interface {
// 	speak() string

// 	move() string
// }

// type Dog struct{}
// type Bird struct{}

// func (d Dog) speak() string {

// 	return "Bark"

// }
// func (d Dog) move() string {

// 	return "Run"

// }

// func (b Bird) speak() string {

// 	return "Chirp"

// }
// func (b Bird) move() string {

// 	return "Fly"

// }

// func describe(a Animal) {
// 	fmt.Println(a.speak(), "-", a.move())

// }

// func main() {

// 	describe(Dog{})

// 	describe(Bird{})

// }

//__Real-World Pattern (Payment System)__

// package main

// import "fmt"

// type paymentMethod interface {
// 	Pay(amount float64) string
// }

// type creditCard struct{}
// type UPI struct{}

// func (c creditCard) Pay(amount float64) string {

// 	return fmt.Sprintf("Paid %.2f using Credit Card", amount)

// }

// func (u UPI) Pay(amount float64) string {

// 	return fmt.Sprintf("Paid %.2f using UPI", amount)

// }

// func paymentProcess(p paymentMethod) {

// 	fmt.Println(p.Pay(500))

// }

// func main() {
// 	paymentProcess(creditCard{})
// 	paymentProcess(UPI{})
// }

// package main

// import "fmt"

// type Shape interface {
// 	Area() float64
// }

// type Circle struct {
// 	Radius float64
// }

// func (c Circle) Area() float64 {

// 	return 3.14 * c.Radius * c.Radius
// }

// func main() {
// 	c := Circle{Radius: 4}

// 	var s Shape = c
// 	fmt.Println(s.Area())
// }

// package main

// import "fmt"

// func printValue(v interface{}) {
// 	fmt.Println(v)
// }

// func main() {

// 	var x int = 10
// 	printValue(x) // int is converted to interface

// }
