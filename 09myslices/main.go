package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Welcome to slices")

	var fruitList = []string{}

	fmt.Printf("Type of fruitlist is %T \n", fruitList)
	fmt.Println("len of fruitlist is", len(fruitList))
	fmt.Println(fruitList)

	fruitList = append(fruitList, "mango", "banana")
	fmt.Println("len of fruitlist is", len(fruitList))
	fmt.Println(fruitList)

	fruitList = append(fruitList[1:])
	// fruitList = fruitList[1:]
	fmt.Println("len of fruitlist is", len(fruitList))
	fmt.Println(fruitList)

	var highScores = make([]int, 1)

	highScores = append(highScores, 10, 2, 6, 20, 50)
	fmt.Println(highScores)

	fmt.Println(sort.IntsAreSorted(highScores))
	sort.Ints(highScores)
	fmt.Println(highScores)

	// how to remove values from slice
	var courses = []string{"javascript", "python", "java", "rust", "angular", "swift"}
	index := 4

	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println(courses)
}
