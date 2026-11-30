package main

import "fmt"

func main() {
	var total, n int64
	for n < 3000000 {
		total += n % 7
		n++
	}
	fmt.Println(total)
}
