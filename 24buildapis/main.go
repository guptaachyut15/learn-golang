package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// models -file

type Course struct {
	CourseId    string  `json:"courseId"`
	CourseName  string  `json:"courseName"`
	CoursePrice float64 `json:"price"`
	Author      *Author `json:"author"`
}

type Author struct {
	AuthorName string `json:"authorName"`
	Website    string `json:"website"`
}

// Fake db
var courses []Course = []Course{}

// middleware

func (c *Course) isEmpty() bool {
	return c.CourseId == "" && c.CourseName == ""
}

func main() {
	r := mux.NewRouter()
	// seeding
	courses = append(courses, Course{CourseId: "1", CourseName: "abcd", CoursePrice: 100, Author: &Author{AuthorName: "xyz", Website: "abcd.dev.in"}})
	courses = append(courses, Course{CourseId: "2"})

	r.HandleFunc("/", homePage).Methods("GET")
	r.HandleFunc("/courses", displayCourses).Methods("GET")
	r.HandleFunc("/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/", addCourse).Methods("POST")
	r.HandleFunc("/{id}", updateCourse).Methods("PUT")
	r.HandleFunc("/{id}", deleteCourse).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000", r))
}

func homePage(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to home page</h1>"))
}

func displayCourses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Inside getOneCourse")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	fmt.Println("Passed id is", params["id"])

	for _, course := range courses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}

	json.NewEncoder(w).Encode("No course found")
}

func addCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")
	w.Header().Set("Content-Type", "application/json")

	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send the body")
	}

	var course Course

	json.NewDecoder(r.Body).Decode(&course)

	if course.isEmpty() {
		json.NewEncoder(w).Encode("Body is empty")
	}

	course.CourseId = strconv.Itoa(rand.Intn(100))

	courses = append(courses, course)

	json.NewEncoder(w).Encode("Data added")
}

func updateCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Inside update course func")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	// if params["id"] == nil {
	// 	json.NewEncoder(w).Encode("Course id not present")
	// }

	if r.Body == nil {
		json.NewEncoder(w).Encode("No body present")
	}

	for index, course := range courses {
		if course.CourseId == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)

			var updatedCourse Course
			_ = json.NewDecoder(r.Body).Decode(&updatedCourse)

			updatedCourse.CourseId = params["id"]
			courses = append(courses, updatedCourse)
			json.NewEncoder(w).Encode("Updated successfully")
			return
		}
	}

	json.NewEncoder(w).Encode("No course found with the given id")

}

func deleteCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Inside delete course function")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, course := range courses {
		if course.CourseId == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)
			json.NewEncoder(w).Encode("Course deleted successfully")
			return
		}
	}

	json.NewEncoder(w).Encode("Course not found")
}
