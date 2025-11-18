package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func reverse(arr []int) {
	left := 0
	right := len(arr) - 1

	for left < right {
		swap(&arr[left], &arr[right])
		left++
		right--
	}
}

func main() {
	var a, b int
	fmt.Scan(&a, &b)

	swap(&a, &b)
	fmt.Println(a, b)

	arr := []int{1, 2, 3, 4, 5}
	fmt.Println("До reverse:", arr)
	reverse(arr)
	fmt.Println("После reverse:", arr)
}
