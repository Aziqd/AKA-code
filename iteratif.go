package main

import "fmt"

func cariMaxMin(data []int, n int, max *int, min *int) {
	*max = data[0]
	*min = data[0]

	for i := 1; i < n; i++ {
		if data[i] > *max {
			*max = data[i]
		}
		if data[i] < *min {
			*min = data[i]
		}
	}
}

func main() {
	data := []int{7, 3, 9, 2, 5}

	var max, min int
	cariMaxMin(data, len(data), &max, &min)

	fmt.Println("Nilai maksimum:", max)
	fmt.Println("Nilai minimum:", min)
}
