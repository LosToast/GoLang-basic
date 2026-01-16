package main

import "fmt"

// there is only for loop in Go no while or do while loop in go

func main(){

	//like while loop
	i:= 1
	for i<3{
		fmt.Println(i)
		i++
	}


	for i:=1;i<5;i++{
	fmt.Println(i)
	}


	//range
	for i:= range 5{
	fmt.Println(i)
	}


}