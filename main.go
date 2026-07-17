package main

import "fmt"

// SumOfDigits calculates the sum of digits of a number
func SumOfDigits(n int) int {
	if n < 0 {
		n = -n
	}
	sum := 0
	for n > 0 {
		sum += n % 10
		n /= 10
	}
	return sum
}

func main() {
	numbers := []int{12345, 987, 100, -456}
	for _, n := range numbers {
		fmt.Printf("Sum of digits of %d is %d\n", n, SumOfDigits(n))
	}
}
