package main

import (
	"fmt"
	"time"
)

func main() {
	i := 1

	switch i {
	case 1:
		fmt.Println("1")
	case 2:
		fmt.Println("2")
	default:
		fmt.Println("Other Value")
	}

	//Multiple Condition

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("Weekends")
	default:
		fmt.Println("Work days")
	}

	//Type switch
	whoAmi := func(param interface{}) {
		switch v := param.(type) {
		case int:
			fmt.Println("int:", v)
		case string:
			fmt.Println("string:", v)
		case bool:
			fmt.Println("bool:", v)
		default:
			fmt.Println("unknown type")
		}

	}
	whoAmi(true)
}
