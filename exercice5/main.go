package main

import "fmt"

func IsSorted(f func(), a int) bool {
	for i := 0; i < len(a)-1; i++ {
		if a[i] > a[i+1] {
			return true
		}
	}
	return false
}

func test(a, b int) int {
	if a > b {
		return 1
	} else if a == b {
		return 0
	} else if a < b {
		return -1
	}
	return 0
}

func main() {
	a1 := []int{1, 2, 3, 4, 5}
	a2 := []int{0, 2, 1, 3}

	result1 := IsSorted(test(10, 5), a1)
	result2 := IsSorted(test(5, 10), a2)

	fmt.Println(result1)
	fmt.Println(result2)
}
