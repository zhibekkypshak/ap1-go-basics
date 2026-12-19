package library

import (
	"bufio"
	"fmt"
	"strings"
)

func RunMenu(reader *bufio.Reader, lib *Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, ok := readInput(reader)
		if !ok {
			return
		}

		switch choice {
		case "1":
			fmt.Print("ID: ")
			id, _ := readInput(reader)

			fmt.Print("Title: ")
			title, _ := readInput(reader)

			fmt.Print("Author: ")
			author, _ := readInput(reader)

			book := Book{
				ID:     id,
				Title:  title,
				Author: author,
			}

			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added!")
			}

		case "2":
			fmt.Print("Enter book ID: ")
			id, _ := readInput(reader)

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed!")
			}

		case "3":
			fmt.Print("Enter book ID: ")
			id, _ := readInput(reader)

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned!")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n",
					book.ID, book.Title, book.Author)
			}

		case "0":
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
