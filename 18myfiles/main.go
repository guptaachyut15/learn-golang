package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func main() {
	_, err := createContent("Hi I am writing in the file")

	if err != nil {
		fmt.Println("Error in creating content", err)
	}

	readContent("./sample.txt")

}

func createContent(content string) (int, error) {
	file, err := os.Create("./sample.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()
	size, err := io.WriteString(file, content)

	if err != nil {
		fmt.Println("Error in writing content to file", err)
		// panic(err)
		return 0, errors.New("Failed to write content")
	}

	return size, nil
}

func readContent(path string) {
	dataByte, err := os.ReadFile(path)

	if err != nil {
		panic(err)
	}
	fmt.Println("Content of the file is", dataByte)
	fmt.Println("Content of the file is", string(dataByte))
}
