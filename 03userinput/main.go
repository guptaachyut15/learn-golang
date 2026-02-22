package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Please rate the pizza")

	input, _ := reader.ReadString('\n')

	fmt.Println("Thanks for rating ", input)
	fmt.Printf("Type of this input is %T \n", input)

}
