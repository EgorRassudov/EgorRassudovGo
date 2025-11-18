package main

import "fmt"

func divmod(a, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

func main() {
	var a, b int
	fmt.Scan(&a, &b)

	if b == 0 {
		fmt.Println("division by zero")
	} else {
		quotient, remainder := divmod(a, b)
		fmt.Println(quotient, remainder)
	}
}
