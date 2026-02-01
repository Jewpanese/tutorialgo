package main

import "fmt"

const PostalToken string = "Postal Token"

func main() {
	var username string = "Ben"
	fmt.Println(username)
	fmt.Printf("Variable is a type: %T \n", username)

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is a type: %T \n", isLoggedIn)

	var smallVal int = 255
	fmt.Println(smallVal)
	fmt.Printf("Variable is a type: %T \n", smallVal)

	var smallFloat float64 = 255.21354001212
	fmt.Println(smallFloat)
	fmt.Printf("Variable is a type: %T \n", smallFloat)

	// default values and aliases
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of type: %T \n", anotherVariable)

	// implicit type
	var website = "hauleraway.com"
	fmt.Println(website)

	// no var style
	numberOfUser := 100000
	fmt.Println(numberOfUser)

	fmt.Println(PostalToken)
	fmt.Printf("Variable is of type: %T \n", PostalToken)

}
