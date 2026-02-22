package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://go.dev/doc/tutorial/create-module"

func main() {
	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	dataType, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	fmt.Println("Content of the website is:\n", string(dataType))
}
