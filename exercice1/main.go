package main

import "fmt"

func AppendRange(min, max int) []int {
	if min > max {
		return nil
	}
	v := []int{}
	for i := min; i < max; i++ {
		v = append(v, i)
	}
	return v
}
func main() {
	fmt.Println(AppendRange(5, 10))
	fmt.Println(AppendRange(10, 5))
}
