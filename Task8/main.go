package main

import "fmt"

func main() {
	var N int

	// Чтение N
	fmt.Scan(&N)

	// Вывод N первых чисел Фибоначчи
	if N >= 1 {
		fmt.Print("0")
	}
	if N >= 2 {
		fmt.Print(" 1")
	}

	a, b := 0, 1
	for i := 3; i <= N; i++ {
		a, b = b, a+b
		fmt.Printf(" %d", b)
	}
}
