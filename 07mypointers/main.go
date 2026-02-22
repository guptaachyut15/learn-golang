package main

import "fmt"

func main() {
	var ptr *int
	value := 10

	ptr = &value

	fmt.Println("Pointer address is", ptr)
	fmt.Println("Pointer address ptr value is", *ptr)
	fmt.Println("Pointer address original value is", value)
	*ptr = 20

	fmt.Println("Pointer address is", ptr)
	fmt.Println("Pointer address ptr value is", *ptr)
	fmt.Println("Pointer address original value is", value)

}
