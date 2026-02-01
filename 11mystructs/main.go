package main

import "fmt"

func main() {
	fmt.Println("Structs in golang")
	// no inheritance in golang, no parent or super

	ben := User{"ben", "ben@go.dev", true, 16}
	fmt.Println(ben)
	fmt.Printf("ben details are: %+v\n", ben)
	fmt.Printf("Name is %v and email is %v.", ben.Name, ben.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
