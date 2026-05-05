package main

import (
	"fmt"
)

func main() {

	var numberPointer = 30
	fmt.Println("alamat memory before:", &numberPointer)
	fmt.Println("value before :", numberPointer)

	change(&numberPointer, 100)
	fmt.Println("alamat memory after:", &numberPointer)
	fmt.Println("value after :", numberPointer)

	var ungker = 30
	var ihi *int = &ungker
	fmt.Println(ungker)
	fmt.Println(ihi)
}

func change(original *int, value int) {
	*original = value
}
