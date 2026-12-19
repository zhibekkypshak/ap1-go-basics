package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/zhibekkypshak/assignment1/company"
	"github.com/zhibekkypshak/assignment1/library"
	"github.com/zhibekkypshak/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	lib := library.NewLibrary()

	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("0. Exit")
		fmt.Print("Choose: ")

		choice, ok := readInput(reader)
		if !ok {
			return
		}

		switch choice {
		case "1":
			library.RunMenu(reader, lib)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice.")
		}

	}
}

func readInput(reader *bufio.Reader) (string, bool) {
	input, err := reader.ReadString('\n')
	if err != nil && input == "" {
		return "", false
	}
	return strings.TrimSpace(input), true
}
