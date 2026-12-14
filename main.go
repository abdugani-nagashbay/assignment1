package main

import "fmt"

func main() {
    for {
        fmt.Println("\n=== Main Menu ===")
        fmt.Println("1. Library")
        fmt.Println("2. Shapes")
        fmt.Println("3. Company")
        fmt.Println("4. Bank")
        fmt.Println("0. Exit")

        var choice int
        fmt.Print("Choose: ")
        fmt.Scan(&choice)

        switch choice {
        case 1:
            fmt.Println("Library")
        case 2:
            fmt.Println("Shapes")
        case 3:
            fmt.Println("Company")
        case 4:
            fmt.Println("Bank")
        case 0:
            return
        default:
            fmt.Println("Invalid choice")
        }
    }
}
