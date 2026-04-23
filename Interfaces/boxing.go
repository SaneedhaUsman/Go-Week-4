package main

import "fmt"

func main() {
	var x int = 10

	var i interface{} = x

	fmt.Println(i)
}
