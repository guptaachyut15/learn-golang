package main

import "fmt"

func main() {
	defer fmt.Println("hello")
	defer fmt.Println("world")
	defer fmt.Println("one")
	// defer fpDefer()
	fpDefer()
	fmt.Println("two")
}

func fpDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}
