package library

import "errors"

// L1: Book structure
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// L2: Library structure
type Library struct {
	Books map[string]Book
}

// Constructor
func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// L3: Add a new book
func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return errors.New("book with this ID already exists")
	}

	l.Books[b.ID] = b
	return nil
}

// L4: Borrow a book
func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return errors.New("book not found")
	}

	if book.IsBorrowed {
		return errors.New("book is already borrowed")
	}

	book.IsBorrowed = true
	l.Books[id] = book

	return nil
}

// L5: Return a book
func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return errors.New("book not found")
	}

	if !book.IsBorrowed {
		return errors.New("book is not borrowed")
	}

	book.IsBorrowed = false
	l.Books[id] = book

	return nil
}

// L6: List available books
func (l *Library) ListAvailableBooks() []Book {
	var available []Book

	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}
