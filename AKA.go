package main

import (
	"fmt"
	"math/rand"
	"time"
)

func generateData(count, min, max int) []int {
	data := make([]int, count)
	for i := 0; i < count; i++ {
		data[i] = rand.Intn(max-min+1) + min
	}
	return data
}

func fibonacciRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacciRecursive(n-1) + fibonacciRecursive(n-2)
}

func fibonacciIterative(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func main() {
	jumlahData := 5
	dataSet := generateData(jumlahData, 30, 40)

	fmt.Printf("Data Generated: %v\n", dataSet)

	fmt.Println("\nStart Recursive...")
	startRecursive := time.Now()

	for _, n := range dataSet {
		result := fibonacciRecursive(n)
		fmt.Printf("Fib(%d) = %d\n", n, result)
	}

	durationRecursive := time.Since(startRecursive)
	fmt.Printf("Recursive Time: %s\n", durationRecursive)

	fmt.Println("\nStart Iterative...")
	startIterative := time.Now()

	for _, n := range dataSet {
		result := fibonacciIterative(n)
		fmt.Printf("Fib(%d) = %d\n", n, result)
	}

	durationIterative := time.Since(startIterative)
	fmt.Printf("Iterative Time: %s\n", durationIterative)

	fmt.Println("\n-----------------------")
	fmt.Printf("Time Difference: %s\n", durationRecursive-durationIterative)
}