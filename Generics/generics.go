// package main

// import "fmt"

// func add[T int | float64](a T, b T) T {

// 	return a + b
// }

// func main() {

// 	fmt.Println(add(3.6, 5.7))

// }

// package main

// import "fmt"

// func printValue[T any](value T) {

// 	fmt.Println(value)
// }

// func main() {

// 	printValue(18)
// 	printValue(10.5)
// 	printValue("Hello")

// }

//__Generic Container__

// package main

// import "fmt"

// type Box[T any] struct {
// 	value T
// 	ans   T
// }

// func (b Box[T]) GetValue() (T, T) {

// 	return b.value, b.ans

// }

// func main() {

// 	boxint := Box[int]{value: 10, ans: 34}
// 	boxstr := Box[string]{value: "Hi", ans: "Bye"}

// 	fmt.Println(boxint.GetValue())
// 	fmt.Println(boxstr.GetValue())

// }

//__Constraint Interface__

// package main

// import "fmt"

// type Number interface {
// 	int | float64
// }

// func add[T Number](a, b T) T {
// 	return a + b

// }

// func main() {

// 	fmt.Println(add(3, 9))
// 	fmt.Println(add(3.5, 9.5))

// }

//__Generics + Methods + Interfaces__

//Generic Shape System

// package main

// import "fmt"

// type Shape interface {
// 	AreaPerimeter() (float64, float64)
// 	Name() string
// }

// type Circle struct {
// 	Radius float64
// }

// type Rectangle struct {
// 	Width  float64
// 	Height float64
// }

// func (c Circle) AreaPerimeter() (float64, float64) {

// 	return 3.14 * c.Radius * c.Radius, 2 * 3.14 * c.Radius

// }

// func (r Rectangle) AreaPerimeter() (float64, float64) {

// 	return r.Width * r.Height, 2 * (r.Width + r.Height)
// }

// func (c Circle) Name() string {

// 	return "Circle"

// }
// func (r Rectangle) Name() string {

// 	return "Rectangle"
// }

// func printShape[X Shape](s X) {

// 	area, perimeter := s.AreaPerimeter()
// 	fmt.Println(s.Name(), " -> Area:", area, "Perimeter: ", perimeter)

// }

// func main() {

// 	c := Circle{Radius: 4}
// 	r := Rectangle{Width: 3, Height: 6}

// 	printShape(c)
// 	printShape(r)

// }

//__Generic Repository Pattern__

// package main

// import "fmt"

// type Repository[T any] struct {
// 	data []T
// }

// func (r *Repository[T]) Add(item T) {

// 	r.data = append(r.data, item)

// }

// func (r Repository[T]) GetAll() []T {

// 	return r.data

// }

// type User struct {
// 	name string
// 	age  int
// }
// type Product struct {
// 	title string
// }

// func main() {

// 	userRepo := Repository[User]{}
// 	productRepo := Repository[Product]{}

// 	userRepo.Add(User{name: "Alice", age: 20})
// 	productRepo.Add(Product{title: "Latop"})

// 	fmt.Println(userRepo.GetAll())
// 	fmt.Println(productRepo.GetAll())

// }

