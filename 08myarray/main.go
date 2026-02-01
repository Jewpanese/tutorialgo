package main

import (
	"fmt"
)

func main() {
	fmt.Println("Welcome to arrays in golang")

	var fruitlist [4]string

	fruitlist[0] = "Apple"
	fruitlist[1] = "Grape"
	fruitlist[2] = "Orange"

	fmt.Println("Fruitlist is: ", fruitlist)
	fmt.Println("Fruitlist is: ", len(fruitlist))

	var veglist = [50]string{"potato", "beans", "boomers"}
	fmt.Println("Vegy list is: ", len(veglist))

}
