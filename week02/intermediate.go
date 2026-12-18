package main

import (
	"fmt"

	"catalogapp/catalog"
)

type Shelf struct {
	titles []string
}

// I1: A value receiver would update only the copy of the slice header.
func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	groups := make(map[string][]catalog.Book)
	for _, book := range books {
		groups[book.Author] = append(groups[book.Author], book)
	}
	return groups
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func intermediate() {
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println("I1: titles on shelf:", len(sh.titles))

	books := []catalog.Book{
		{Title: "Let's Go", Author: "Alex Edwards"},
		{Title: "Learning Go", Author: "Jon Bodner"},
		{Title: "Let's Go Further", Author: "Alex Edwards"},
	}
	groups := byAuthor(books)
	fmt.Println("I2: books by Alex Edwards")
	for _, book := range groups["Alex Edwards"] {
		fmt.Println(book.Title)
	}

	// I3: Predict [1 2 99 4]. The slice still has room in the same array.
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println("I3:", nums)

	fmt.Print("I4: ")
	show(emptyFinder{}, 42)
}
