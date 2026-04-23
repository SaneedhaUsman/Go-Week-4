// package main

// import "fmt"

// func main() {
// 	var a int = 10
// 	var b float64
// 	b = float64(a)

// 	fmt.Println(a)
// 	fmt.Println(b)

// }
// package main

// import "fmt"

// func main() {
// 	x := 4

// 	b := float64(x)

// 	z := int(b)
// 	fmt.Println(x)
// 	fmt.Println(b)

// 	fmt.Println(z)

// }

//__Integer ↔ String__

// package main

// import (
// 	"fmt"
// 	"strconv"
// )

// func main() {

// 	s := strconv.Itoa(10)

// 	fmt.Println("String value: ", s)
// 	n, err := strconv.Atoi(s)

// 	if err != nil {
// 		fmt.Println("Error converting string to int", err)
// 		return
// 	}
// 	fmt.Println("Integer value: ", n)
// }
