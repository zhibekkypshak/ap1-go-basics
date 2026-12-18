package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/zhibekkypshak/assignment1_ap1/library"
)

func main() {
	runLibrary()
}

func runLibrary() {
	lib := library.NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice := readInput(reader)

		switch choice {
		case "1":
			fmt.Print("ID: ")
			id := readInput(reader)

			fmt.Print("Title: ")
			title := readInput(reader)

			fmt.Print("Author: ")
			author := readInput(reader)

			book := library.Book{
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
			id := readInput(reader)

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed!")
			}

		case "3":
			fmt.Print("Enter book ID: ")
			id := readInput(reader)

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

func readInput(reader *bufio.Reader) string {
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
