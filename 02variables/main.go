package main

import "fmt"

// walrus operator not valid outside function
// abcd:=6000

const LoginToken = "sagdjkahkh" //started with capital letter simply means its public variable

func main() {
	var userName string = "abcd"
	fmt.Println(userName)
	fmt.Printf("Type of user name is: %T \n", userName)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("Type is: %T \n", isLoggedIn)

	var intValue int = 2557777
	fmt.Println(intValue)
	fmt.Printf("Type is: %T \n", intValue)

	var floatValue float64 = 256.8786789
	fmt.Println(floatValue)
	fmt.Printf("Type is: %T \n", floatValue)

	// default values
	var intDefaultValue int
	fmt.Println(intDefaultValue)

	// default values
	var strDefaultValue string
	fmt.Println(strDefaultValue)

	// default values
	var floatDefaultValue float64
	fmt.Println(floatDefaultValue)

	// default values
	var boolDefaultValue bool
	fmt.Println(boolDefaultValue)

	// implicit style
	var name = "abcd"
	// automatically assigned string datatype by lexer
	fmt.Println(name)
	fmt.Printf("type of name is %T \n", name)

	// no var style
	numerOfUsers := 3000
	fmt.Println(numerOfUsers)

	fmt.Println(LoginToken)
	fmt.Printf("type of name is %T \n", LoginToken)

}
