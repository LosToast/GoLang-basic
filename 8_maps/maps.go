package main

import "fmt"

func main() {
	var m = make(map[string]string)

	//setting elements
	m["lang"] = "Golang"
	m["lang2"] = "Java"

	//getting elements
	fmt.Println(m["lang"])
	fmt.Println(m["lang2"])
}