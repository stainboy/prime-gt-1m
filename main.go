package main

import (
	"fmt"
	"math"
)

// isPrime checks if a number is prime using trial division up to square root
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	// Only check odd divisors up to square root
	limit := int(math.Sqrt(float64(n)))
	for i := 3; i <= limit; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// findNextPrime finds the smallest prime number greater than the given number
func findNextPrime(start int) int {
	candidate := start + 1
	for {
		if isPrime(candidate) {
			return candidate
		}
		candidate++
	}
}

func main() {
	const threshold = 1000000

	fmt.Printf("Finding the smallest prime number greater than %d...\n", threshold)

	prime := findNextPrime(threshold)

	fmt.Printf("\nResult: %d\n", prime)
	fmt.Printf("\nThe smallest prime number greater than %d is: %d\n", threshold, prime)
}
