package main

import (
	"encoding/json"
	"fmt"
)

type Course struct {
	Name     string   `json:"course_name"`
	Price    float64  `json:"price"`
	Website  string   `json:"website"`
	Password string   `json:"-"`
	Tags     []string `json:"course_tags,omitempty"`
}

func main() {
	// encodeJson()
	decodeJson()
}

func encodeJson() {
	courses := []Course{
		{"Golang", 54.99, "ytb.com", "XXX", []string{"awesome", "course"}},
		{"Java", 50.99, "ytb.com", "yyyy", []string{"awesome", "course"}},
		{"C++", 5.99, "ytb.com", "zzz", nil},
	}

	coursesJson, err := json.MarshalIndent(courses, "", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s", coursesJson)
}

func decodeJson() {
	jsonFromWeb := []byte(`
	{
                "course_name": "Java",
                "price": 50.99,
                "website": "ytb.com",
                "course_tags": [
                        "awesome",
                        "course"
                ]
        }
	`)

	isJsonValid := json.Valid(jsonFromWeb)
	var jsonCourse Course
	jsonObj := make(map[string]any)

	if isJsonValid {
		json.Unmarshal(jsonFromWeb, &jsonCourse)
		fmt.Printf("%#v\n", jsonCourse)

		json.Unmarshal(jsonFromWeb, &jsonObj)

		for k, v := range jsonObj {
			fmt.Printf("Key is %v and value is %v and type of value is %T\n", k, v, v)
		}

		tags, ok := jsonObj["course_tags"].([]any)

		if !ok {
			fmt.Println("course_tags is not an array")
			return
		}

		for _, v := range tags {
			fmt.Println(v)
		}

	} else {
		fmt.Println("JSON IS NOT VALID")
	}
}
