package main

import "fmt"

func main() {
	fmt.Println("Welcome to the simple calculator!")
	fmt.Println("Choose an action:")
	fmt.Println("1 - Addition")
	fmt.Println("2 - Subtraction")
	fmt.Println("3 - Multiplication")
	fmt.Println("4 - Division")
	fmt.Println("5 - Remainder")
	fmt.Println("0 - Exit")

	var actionNumber int
	var a int
	var b int

	fmt.Scan(&actionNumber)

	for actionNumber != 0 {
		switch actionNumber {
		case 1:
			fmt.Println("You have chosen addition")
			fmt.Print("Input two interger numbers: ")
			fmt.Scan(&a, &b)
			fmt.Println("Sum = ", a+b)
		case 2:
			fmt.Println("You have chosen subraction")
			fmt.Print("Input two interger numbers: ")
			fmt.Scan(&a, &b)
			fmt.Println("Sum = ", a-b)
		case 3:
			fmt.Println("You have chosen multiplication")
			fmt.Print("Input two interger numbers: ")
			fmt.Scan(&a, &b)
			fmt.Println("Sum = ", a*b)
		case 4:
			fmt.Println("You have chosen division")
			fmt.Print("Input two interger numbers: ")
			fmt.Scan(&a, &b)
			fmt.Println("Sum = ", a/b)
		case 5:
			fmt.Println("You have chosen remainder")
			fmt.Print("Input two interger numbers: ")
			fmt.Scan(&a, &b)
			fmt.Println("Sum = ", a%b)
		case 0:
			fmt.Println("Closing simple calculator...")
			return
		default:
			fmt.Println("Invalid input!")
		}

		fmt.Println("Choose an action:")
		fmt.Println("1 - Addition")
		fmt.Println("2 - Subtraction")
		fmt.Println("3 - Multiplication")
		fmt.Println("4 - Division")
		fmt.Println("5 - Remainder")
		fmt.Println("0 - Exit")

		fmt.Scan(&actionNumber)
	}
}
