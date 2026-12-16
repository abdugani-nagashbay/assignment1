package main

import (
	"fmt"
	"github.com/abdugani-nagashbay/assignment1/bank"
	"github.com/abdugani-nagashbay/assignment1/company"
	"github.com/abdugani-nagashbay/assignment1/internal/console"
	"github.com/abdugani-nagashbay/assignment1/library"
	"github.com/abdugani-nagashbay/assignment1/shapes"
)

func main() {
	for {
		fmt.Println("\n=== Main Menu ===\n1. Library\n2. Shapes\n3. Company\n4. Bank\n0. Exit")
		choice, ok := console.Read("Choose: ")
		if !ok {
			return
		}
		switch choice {
		case "1":
			library.Run()
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run()
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
