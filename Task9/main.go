package main

import "fmt"

func sumTwo(a, b int) int {
	return a + b
}

func sumVariadic(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main() {
	var a, b int
	fmt.Scan(&a, &b)

	result1 := sumTwo(a, b)
	fmt.Println(result1)

	result2 := sumVariadic(a, b)
	fmt.Println(result2)

	fmt.Println(sumVariadic(1, 2, 3, 4, 5))
	fmt.Println(sumVariadic(a, b, 10))
}
