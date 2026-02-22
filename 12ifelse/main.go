package main

import "fmt"

func main() {
	loginCount := 40
	var result string

	if loginCount < 10 {
		result = "regular user"
	} else if loginCount < 50 {
		result = "active user"
	} else {
		result = "Wow"
	}

	fmt.Println(result)

	if num := 3; num < 10 {
		fmt.Println("num is less than 10")
	} else {
		fmt.Println("num is greater than 10")
	}
}
