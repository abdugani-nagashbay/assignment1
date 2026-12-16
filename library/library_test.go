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

func TestLibraryRejectsBlankFields(t *testing.T) {
	for _, book := range []Book{
		{ID: " \t", Title: "Go", Author: "Writer"},
		{ID: "1", Title: " \t", Author: "Writer"},
		{ID: "1", Title: "Go", Author: " \t"},
	} {
		var l Library
		if err := l.AddBook(book); err == nil {
			t.Fatalf("accepted blank field: %+v", book)
		}
		if len(l.Books) != 0 {
			t.Fatal("rejected book changed library")
		}
	}
}

func TestZeroValueLibrary(t *testing.T) {
	var l Library
	book := Book{ID: "1", Title: "Go Programming", Author: "A Writer"}
	if err := l.AddBook(book); err != nil {
		t.Fatal(err)
	}
	if l.Books[book.ID] != book {
		t.Fatal("book was not stored")
	}
	if err := l.AddBook(Book{ID: "1", Title: "Replacement", Author: "Other"}); err == nil {
		t.Fatal("accepted duplicate")
	}
	if l.Books[book.ID] != book {
		t.Fatal("duplicate replaced original book")
	}
}
