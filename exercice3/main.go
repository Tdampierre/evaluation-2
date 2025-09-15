package main

import "fmt"

func SplitWhiteSpaces(s string) []string {
	v := []string{}
	for i := 0; i <= len(s); i++ {
		if s[i] == "-" {
			v = append(v)
		}
		fmt.Println("\n")
	}
	return v
}

func main() {
	fmt.Println(SplitWhiteSpaces("Hello World"))
	fmt.Println(SplitWhiteSpaces("Jenesuispas un hero"))
}
