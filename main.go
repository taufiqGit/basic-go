package main

import (
	"basic-go/array"
	"basic-go/loop"
	"basic-go/method"
	"fmt"
)

func main() {
	fmt.Println("Hello, World!")
	loop.LoopLearn()
	array.ArrayLearn()
	user := method.User{Name: "John", Age: 30, Email: "john@example.com"}
	fmt.Println(user.SebutNama())

	minio := method.Mandor{Jeneng: "manap", Omah: "soyaos", Kemampuan: "komins"}
	fmt.Println(minio.Mosio())
}
