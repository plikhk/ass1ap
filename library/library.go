package library

import (
	"bufio"
	"errors"
	"fmt"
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
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return errors.New("book is already borrowed")
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return errors.New("book is not borrowed")
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var res []Book
	for _, b := range l.books {
		if !b.IsBorrowed {
			res = append(res, b)
		}
	}
	return res
}

func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()
	readLine := func(prompt string) string {
		fmt.Print(prompt)
		if scanner.Scan() {
			return strings.TrimSpace(scanner.Text())
		}
		return ""
	}
	for {
		fmt.Println("\nLibrary: 1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		switch readLine("> ") {
		case "1":
			b := Book{
				ID:     readLine("ID: "),
				Title:  readLine("Title: "),
				Author: readLine("Author: "),
			}
			if err := lib.AddBook(b); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := lib.BorrowBook(readLine("ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(readLine("ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			for _, b := range lib.ListAvailableBooks() {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		}
	}
}
