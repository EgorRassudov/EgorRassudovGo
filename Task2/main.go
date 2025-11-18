package main

import (
	"fmt"
)

func main() {
	a := 10
	b := 3.14
	s := "golang"
	ok := true

	fmt.Println(a, b, s, ok)
	fmt.Printf("%d %.2f %s %t\n", a, b, s, ok)
	fmt.Printf("%.2f\n", b)
}
