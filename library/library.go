package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(book Book) {
	l.books[book.ID] = book
}

func (l *Library) BorrowBook(id string) bool {
	book, ok := l.books[id]
	if !ok {
		return false
	}
	if book.IsBorrowed {
		return false
	}

	book.IsBorrowed = true
	l.books[id] = book

	return true
}

func (l *Library) ReturnBook(id string) bool {
	book, ok := l.books[id]
	if !ok {
		return false
	}
	if !book.IsBorrowed {
		return false
	}

	book.IsBorrowed = false
	l.books[id] = book

	return true
}

func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book

	for _, book := range l.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}

	return availableBooks
}

func readInput(scanner *bufio.Scanner, message string) string {
	fmt.Print(message)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func RunMenu() {
	lib := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n 67 Library Menu 67")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back to main menu")

		choice := readInput(scanner, "Choose an option: ")

		switch choice {
		case "1":
			id := readInput(scanner, "Enter book ID: ")
			title := readInput(scanner, "Enter book title: ")
			author := readInput(scanner, "Enter author: ")

			book := Book{
				ID:     id,
				Title:  title,
				Author: author,
			}

			lib.AddBook(book)
			fmt.Println("Book added successfully")

		case "2":
			id := readInput(scanner, "Enter book ID: ")

			if lib.BorrowBook(id) {
				fmt.Println("Book borrowed successfully")
			} else {
				fmt.Println("Book not found or already borrowed")
			}

		case "3":
			id := readInput(scanner, "Enter book ID: ")

			if lib.ReturnBook(id) {
				fmt.Println("Book returned successfully")
			} else {
				fmt.Println("Book not found or was not borrowed")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books")
			} else {
				fmt.Println("\nAvailable books:")

				for _, book := range books {
					fmt.Printf("ID: %s | Title: %s | Author: %s\n",
						book.ID, book.Title, book.Author)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
