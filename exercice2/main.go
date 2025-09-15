package main

import "fmt"

func AssStr(arg ...string) string {
	cdc := ""
	for i := 0; i < len(arg); i++ {
		if arg[i] != "" || arg[i] != "\t" || arg[i] != "\n" {
			cdc += arg[i]
		}
		cdc += "\n"
	}
	return cdc
}
func main() {
	fmt.Println(AssStr("Hello World"))
	fmt.Println(AssStr("Hello", " ", "World"))
	fmt.Println(AssStr("12345"))
}
