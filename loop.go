package main

import "fmt"

func main() {
	var i = 1
	for {
		fmt.Println(i)
		i++
		if i > 10 {
			break
		}
	}

	var str = "zxcvbnm"
	fmt.Println(str)
	for i, v := range str {
		fmt.Println(i, string(v))
	}
}
