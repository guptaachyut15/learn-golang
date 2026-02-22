package main

import "fmt"

func main() {
	// days := []string{}
	days := make([]string, 7)
	days[0] = "Monday"
	days[1] = "Tuesday"
	days[2] = "Wednesday"
	days[3] = "Thursday"
	days[4] = "Friday"
	days[5] = "Saturday"
	days[6] = "Sunday"

	fmt.Println(days)

	// for i := 0; i < len(days); i++ {
	// 	fmt.Println(days[i])
	// }

	// for i, v := range days {
	// 	fmt.Println(i)
	// 	fmt.Println(v)
	// }

	rougueValue := 1

	for rougueValue <= 10 {
		if rougueValue == 2 {
			goto banner
		}
		if rougueValue == 5 {
			break
		}

		fmt.Println(rougueValue)
		rougueValue += 1
	}

banner:
	fmt.Println("This is some banner")
}
