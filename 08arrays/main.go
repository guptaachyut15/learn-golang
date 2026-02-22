package main

import "fmt"

func main() {
	fmt.Println("Welcome to arrays in golang")

	var fruitList [4]string

	fruitList[0] = "apple"
	fruitList[1] = "mango"
	fruitList[3] = "peach"

	fmt.Println(fruitList)
	fmt.Println(len(fruitList))

	// var vegList = [3]string{"beans", "potato", "spinach"}
	vegList := [3]string{"beans", "potato", "spinach"}
	vegList[1] = "brinjal"

	fmt.Println(vegList)
}
