package main

import "fmt"

func main() {
	fmt.Println("Maps in Golang")

	languages := make(map[string]string)

	languages["js"] = "Javascript"
	languages["rb"] = "Ruby"
	languages["py"] = "Python"

	fmt.Println("List of all Languages: ", languages)
	fmt.Println("JS is short for: ", languages["js"])

	delete(languages, "rb")
	fmt.Println("List of all Languages: ", languages)

	// loops are interesting in golang

	for _, value := range languages {
		fmt.Printf("For key v, value is %v\n", value)
	}

}
