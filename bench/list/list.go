package main

import "fmt"

func main() {
	numbers := make([]int64, 0, 200000)
	for i := int64(1); i <= 200000; i++ {
		numbers = append(numbers, i)
	}
	squares := make([]int64, 0, len(numbers))
	for _, n := range numbers {
		squares = append(squares, n*n)
	}
	var evens []int64
	for _, n := range squares {
		if n%2 == 0 {
			evens = append(evens, n)
		}
	}
	var sum int64
	for _, n := range evens {
		sum += n
	}
	fmt.Println(sum)
}
