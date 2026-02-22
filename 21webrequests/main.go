package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	// ReadDataFromServer("http://localhost:3000/api/data")
	// PerformPostJsonData("http://localhost:3000/api/echo-json")
	PerformPostFormData("http://localhost:3000/api/echo-form")
}

func ReadDataFromServer(Url string) {
	response, err := http.Get(Url)

	fmt.Println(response.Status)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	var responseString strings.Builder
	dataByte, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	responseString.Write(dataByte)
	fmt.Println(responseString.String())
	// fmt.Println(string(dataByte))
}

func PerformPostJsonData(url string) {
	requestBody := strings.NewReader(`
	{
		"name":"abcd",
		"something":"something"
	}
	`)

	response, err := http.Post(url, "application/json", requestBody)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	dataByte, _ := io.ReadAll(response.Body)
	fmt.Println(string(dataByte))
}

func PerformPostFormData(myUrl string) {

	body := url.Values{}

	body.Add("abcd", "1234")
	body.Add("a11", "1")
	body.Add("ajj", "123")

	response, err := http.PostForm(myUrl, body)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	dataByte, _ := io.ReadAll(response.Body)

	fmt.Println(string(dataByte))
}
