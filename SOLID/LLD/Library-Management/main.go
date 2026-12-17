package main

import (
	"errors"
	"fmt"
)

type Book struct {
	ID          int
	Title       string
	Author      string
	isAvailable bool
}

var MaxBorrowLimit int = 5

type Member struct {
	ID            int
	Name          string
	BorrowedBooks map[int]bool
}

type Library struct {
	books   map[int]*Book
	members map[int]*Member
}

func NewLibrary() *Library {
	library := &Library{
		books:   make(map[int]*Book),
		members: make(map[int]*Member),
	}
	return library
}

func (l *Library) AddBook(book *Book) {
	l.books[book.ID] = book
}

func (l *Library) RegisterMember(member *Member) error {
	member, exists := l.members[member.ID]
	if exists {
		return errors.New("member already exists")
	}
	l.members[member.ID] = member
	return nil
}

func (l *Library) BorrowBook(memberID int, bookID int) error {
	member, exists := l.members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	book, exists := l.books[bookID]
	if !exists {
		return errors.New("book copy not found")
	}

	if len(member.BorrowedBooks) >= MaxBorrowLimit {
		return errors.New("maximum borrowing limit reached")
	}
	if !book.isAvailable {
		return errors.New("book copy is not available")
	}
	book.isAvailable = false
	member.BorrowedBooks[bookID] = true
	return nil
}

func (l *Library) ReturnBook(memberID int, bookID int) error {
	member, exists := l.members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	book, exists := l.books[bookID]
	if !exists {
		return errors.New("book copy not found")
	}

	if _, borrowed := member.BorrowedBooks[bookID]; !borrowed {
		return errors.New("member has not borrowed this book")
	}
	delete(member.BorrowedBooks, bookID)
	book.isAvailable = true

	fmt.Println("Book returned successfully")
	return nil
}

func (l *Library) ListAvailableBooks() []*Book {
	var availableBooks []*Book

	for _, book := range l.books {
		if book.isAvailable {
			availableBooks = append(availableBooks, book)
		}
	}

	return availableBooks
}

func main() {
	library := NewLibrary()

	library.AddBook(&Book{
		ID:          101,
		Title:       "Clean Code",
		Author:      "Robert Martin",
		isAvailable: true,
	})

	library.AddBook(&Book{
		ID:          102,
		Title:       "Go Programming",
		Author:      "Alan A. A. Donovan",
		isAvailable: true,
	})

	library.RegisterMember(&Member{
		ID:   1,
		Name: "Sindhu",
	})
	//get books in return and can print it or can pass to other api
	books := library.ListAvailableBooks()
	fmt.Println(books)
}

//we can implement observer pattern to notify everyone
//we can use strategy pattern to set the maxBorrowedLimits based on the policy(student,staff etc)
