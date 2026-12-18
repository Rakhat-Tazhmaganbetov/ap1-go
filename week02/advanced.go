package main

import (
	"fmt"

	"catalogapp/catalog"
)

type SliceCatalog struct {
	books []catalog.Book
}

func (s SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, book := range s.books {
		if book.ID == id {
			return book, nil
		}
	}
	return catalog.Book{}, catalog.ErrNotFound
}

func advanced() {
	c := catalog.New()
	books := []catalog.Book{
		{ID: 10, Title: "Go", Author: "Jon Bodner", Year: 2024},
		{ID: 20, Title: "Dune", Author: "Frank Herbert", Year: 1965},
		{ID: 30, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
	}
	for _, book := range books {
		if err := c.Add(book); err != nil {
			fmt.Println(err)
			return
		}
	}

	if err := c.Rename(10, "Learning Go"); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print("A1: after rename: ")
	show(c, 10)

	fmt.Println("A2: titles containing GO")
	for _, book := range c.Search("GO") {
		fmt.Println(book.Title)
	}

	if err := c.Remove(20); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("A3: after removing ID 20")
	show(c, 20)
	show(c, 30)

	fmt.Print("A4: slice lookup: ")
	show(SliceCatalog{books: c.All()}, 30)
}
