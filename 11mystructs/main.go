package main

import "fmt"

func main() {
	fmt.Println("structs in  golang")

	// var john User = User{"John", "john@abc.com", true, 20}
	john := User{"John", "john@abc.com", true, 20}
	fmt.Println(john)
	fmt.Printf("John details are %+v \n", john)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
