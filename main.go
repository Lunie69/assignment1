package main

import (
	"fmt"

	"github.com/Lunie69/assignment1/bank"
	"github.com/Lunie69/assignment1/company"
	"github.com/Lunie69/assignment1/library"
	"github.com/Lunie69/assignment1/shapes"
)

func main() {
	for {
		fmt.Println("\n 67 Main Menu 67")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		var choice string
		fmt.Print("Choose: ")
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.RunShapes()
		case "3":
			company.RunMenu()
		case "4":
			bank.RunMenu()
		case "0":
			fmt.Println("bye stranger")
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
