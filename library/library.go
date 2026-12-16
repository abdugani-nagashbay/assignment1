package library

import (
	"fmt"
	"strings"

	"github.com/abdugani-nagashbay/assignment1/internal/console"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if strings.TrimSpace(b.ID) == "" || strings.TrimSpace(b.Title) == "" || strings.TrimSpace(b.Author) == "" {
		return fmt.Errorf("ID, title and author are required")
	}
	if l.Books == nil {
		l.Books = make(map[string]Book)
	}
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}

	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed")
	}

	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}

	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := []Book{}

	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}
func (l *Library) CountBorrowed() int {
	count := 0
	for _, book := range l.Books {
		if book.IsBorrowed {
			count++
		}
	}
	return count
}
func Run() {
	lib := NewLibrary()
	for {
		fmt.Println("\n=== Library ===\n1. Add book\n2. Borrow\n3. Return\n4. List available\n5. Count borrowed\n0. Back")
		choice, ok := console.Read("Choose: ")
		if !ok {
			return
		}
		switch choice {
		case "1":
			id, ok := console.Read("ID: ")
			if !ok {
				return
			}
			title, ok := console.Read("Title: ")
			if !ok {
				return
			}
			author, ok := console.Read("Author: ")
			if !ok {
				return
			}
			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2", "3":
			id, ok := console.Read("ID: ")
			if !ok {
				return
			}
			var err error
			if choice == "2" {
				err = lib.BorrowBook(id)
			} else {
				err = lib.ReturnBook(id)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Operation completed.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range books {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}
		case "5":
			fmt.Printf("Borrowed books: %d\n", lib.CountBorrowed())
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
