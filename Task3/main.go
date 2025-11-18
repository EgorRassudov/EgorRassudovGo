package main

import "fmt"

func main() {
	const PI = 3.14159

	var r float64
	fmt.Print("Введите радиус: ")
	fmt.Scan(&r)

	area := PI * r * r

	fmt.Printf("Area = %.3f\n", area)
}
