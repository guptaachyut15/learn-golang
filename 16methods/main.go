package main

import "fmt"

func main() {
	fmt.Println("structs in  golang")

	// var john User = User{"John", "john@abc.com", true, 20}
	john := User{"John", "john@abc.com", false, 20}
	fmt.Println(john)
	fmt.Printf("John details are %+v \n", john)
	john.getStatus()
	john.setEmail("abc@abc.com")
	fmt.Printf("John details are %+v \n", john)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) getStatus() {
	fmt.Println("Current status", u.Status)
}

// by default object is passed by value
func (u *User) setEmail(email string) {
	u.Email = email
	fmt.Println("email of the user is", u.Email)
}
