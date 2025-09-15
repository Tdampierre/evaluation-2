package main

import "fmt"

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	if f("") {
		count++
	}
	return count
}

func f(s string) bool {
	for i := 0; i <= len(s); i++ {
		if i == 'a' || i == 'e' || i == 'i' || i == 'o' || i == 'u' || i == 'y' {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(CountIf(f, []string{"hello", "world", "aeiou", "y"}))
	fmt.Println(CountIf(f, []string{"ciel"}))
}
