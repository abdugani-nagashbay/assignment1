package library

import "testing"

func TestLibrary(t *testing.T) {
	l := NewLibrary()
	if len(l.ListAvailableBooks()) != 0 {
		t.Fatal("empty library")
	}
	if l.BorrowBook("missing") == nil || l.ReturnBook("missing") == nil {
		t.Fatal("missing book accepted")
	}
	b := Book{ID: "1", Title: "Go Basics", Author: "A Writer"}
	if l.AddBook(b) != nil || l.AddBook(b) == nil {
		t.Fatal("duplicate handling")
	}
	if l.ReturnBook("1") == nil {
		t.Fatal("unborrowed return")
	}
	if l.BorrowBook("1") != nil || !l.Books["1"].IsBorrowed || l.BorrowBook("1") == nil || len(l.ListAvailableBooks()) != 0 {
		t.Fatal("borrow handling")
	}
	if l.ReturnBook("1") != nil || l.Books["1"].IsBorrowed || l.ReturnBook("1") == nil || len(l.ListAvailableBooks()) != 1 {
		t.Fatal("return handling")
	}
	if l.AddBook(Book{}) == nil {
		t.Fatal("empty fields accepted")
	}
}
