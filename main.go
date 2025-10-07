package main

import "fmt"

func main() {
	fmt.Println(Zeros(5))
}

func Zeros(n int) int {
	zeros := 0
	for i := 5; i <= n; i *= 5 {
		zeros += n / i
	}
	return zeros
}
