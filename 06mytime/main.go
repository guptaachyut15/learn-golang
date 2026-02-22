package main

import (
	"fmt"
	"time"
)

func main() {
	presentTime := time.Now()

	fmt.Println("Current time is", presentTime)

	fmt.Println("formatted time", presentTime.Format("02-01-2006 15:04:05 Monday"))

}
