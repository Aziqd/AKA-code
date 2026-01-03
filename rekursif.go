package main

import "fmt"

func findMaxMinRekursif(data []int, n int, max *int, min *int) {
	if n == 1 {
		*max = data[0]
		*min = data[0]
		return
	}

	findMaxMinRekursif(data, n-1, max, min)

	if data[n-1] > *max {
		*max = data[n-1]
	}
	if data[n-1] < *min {
		*min = data[n-1]
	}
}

func main() {
	data := []int{7, 3, 9, 2, 5}
	n := len(data)

	var max, min int
	findMaxMinRekursif(data, n, &max, &min)

	fmt.Println("Max:", max)
	fmt.Println("Min:", min)
}
