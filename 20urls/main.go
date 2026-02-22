package main

import (
	"fmt"
	"net/url"
)

const myUrl = "https://abcd.go.com/payment/123?name=hhh&amount=5000"

func main() {
	result, _ := url.Parse(myUrl)
	fmt.Println(result)
	fmt.Println(result.Host)
	fmt.Println(result.Path)
	fmt.Println(result.RawPath)
	fmt.Println(result.RawQuery)

	qparam := result.Query()

	for key, val := range qparam {
		fmt.Printf("Value against key %v is %v\n", key, val)
	}

	partsOfUrl := &url.URL{
		Scheme:   "https",
		Host:     "hhh.go.com",
		Path:     "jjj",
		RawQuery: "abc=19&uu=8",
	}

	anotherUrl := partsOfUrl.String()
	fmt.Println(anotherUrl)
}
