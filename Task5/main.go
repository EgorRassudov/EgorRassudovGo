package main

import "fmt"

func main() {
	var x int

	fmt.Print("Введите x: ")
	fmt.Scan(&x)
	fmt.Printf("Начальное значение: %d\n", x)

	x = x + 3
	fmt.Printf("После x = x + 3: %d\n", x)

	x += 2
	fmt.Printf("После x += 2: %d\n", x)

	x *= 4
	fmt.Printf("После x *= 4: %d\n", x)

	x -= 10
	fmt.Printf("После x -= 10: %d\n", x)

	fmt.Printf("Финальное значение: %d\n", x)
}
