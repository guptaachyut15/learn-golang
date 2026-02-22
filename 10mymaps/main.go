package main

import "fmt"

func main() {

	languages := make(map[string]string)

	languages["JS"] = "Javascript"
	languages["RB"] = "Ruby"
	languages["PY"] = "Python"

	fmt.Println(languages)
	delete(languages, "JS")
	fmt.Println(languages)

	for key, value := range languages {
		fmt.Printf("Value for key %v is %v \n", key, value)
	}
}
