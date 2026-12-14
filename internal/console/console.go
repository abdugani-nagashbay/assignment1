package console

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// A shared scanner prevents buffered input from being lost between menus.
var scanner = bufio.NewScanner(os.Stdin)

func Read(prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Input error:", err)
		}
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}
