package main

import "fmt"

const pi float32 = 3.14

func main() {

	var userAge int = 24
	fmt.Println("User Age is:", userAge)

	// assign
	userAge = 25
	fmt.Println("User Age is:", userAge)

	userAge = 36
	fmt.Println("User Age is:", userAge)

	var radius float32 = 5.0
	var area float32 = 0.0

	area = pi * radius * radius
	fmt.Println("Area of Circle is:", area)

	radius = 20.235
	area = pi * radius * radius
	fmt.Println("Area of Circle is:", area)

	// Format output with 2 decimal places
	fmt.Printf("Area is: %.2f\n", area)

}