package main

import "fmt"

func main() {
	func() {
		fmt.Println("anonymous func")
	}()

	// ans := addTwo(5, 6)
	ans, _ := advanceAdd(4, 5, 6, 6)
	fmt.Println(ans)
}

func addTwo(num1 int, num2 int) int {
	return num1 + num2
}

func advanceAdd(nums ...int) (int, string) {
	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum, "Some important message"
}
