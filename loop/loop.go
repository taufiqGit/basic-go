package loop

import "fmt"

func LoopLearn() {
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

	for i := 0; i < 10; i++ {
		for j := 0; j < i; j++ {
			fmt.Print(j, " ")
		}
		fmt.Println("\n")
	}
}
