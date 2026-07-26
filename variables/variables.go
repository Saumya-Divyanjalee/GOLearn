package main

import "fmt"

func main(){
	fmt.Println("Saumya")
	fmt.Println("Saumya")
	fmt.Println("Saumya")
	 
	fmt.Print("Saumya")
	fmt.Print("Saumya")
	fmt.Print("Saumya")
	fmt.Println("Saumya")


	fmt.Println(10+20);
	fmt.Println(10-20);
	fmt.Println(10*20);
	fmt.Println(10/20);

	fmt.Println(30+20);
	fmt.Println(30-20);
	fmt.Println(30*20);
	fmt.Println(30/20);


	// Data types in Go are:

	// int
	// string
	// float
	// bool


	var firstNumber int = 10;
	var secondNumber int = 20;

	fmt.Println(firstNumber + secondNumber);
	fmt.Println(firstNumber - secondNumber);
	fmt.Println(firstNumber * secondNumber);
	fmt.Println(firstNumber / secondNumber);

	var userName string = "saumya";
	fmt.Println("Hello " + userName);

	var userScore float32 = 99.99;
	var userBalance float64 = 1000.99;

	fmt.Println(userScore, userBalance);

	fmt.Printf("Type: %T", userScore);
	fmt.Printf("Type: %T\n", userBalance);

	var isUsesrFound bool = true;
	var isUserNotFound bool = false;

	fmt.Println(isUsesrFound);
	fmt.Println(isUserNotFound);

	var firstName, lastName string = "Saumya", "Divyanjalee";
	fmt.Println(firstName, lastName);

	newUserName := "Saumya";
	fmt.Println(newUserName);

	newUserID := 001;
	fmt.Println(newUserID);
	fmt.Printf("Type: %T\n", newUserID);


}