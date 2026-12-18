package main

import (
	"fmt"

	"catalogapp/catalog"
)

type Member struct {
	ID          int
	Name, Email string
}

func main() {
	b1()
	b2()
	b3()
	b4()
}

func b1() {
	fmt.Println("B1")
	a := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}
	var b Member
	b.ID = 2
	b.Name = "Daniyar"
	b.Email = "daniyar@example.com"
	fmt.Printf("%+v\n%+v\n", a, b)
}

func b2() {
	fmt.Println("B2")
	// Prediction (len, cap): s = (2, 3), t = (3, 3), u = (4, 6).
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
}

func b3() {
	fmt.Println("B3")
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]
		switch {
		case !ok:
			fmt.Println(name, "no such student")
		case score == 0:
			fmt.Println(name, "score 0 (present)")
		default:
			fmt.Println(name, "score", score)
		}
	}
}

func b4() {
	fmt.Println("B4")
	books := []catalog.Book{
		{Title: "Let's Go", Year: 2022},
		{Title: "The Go Programming Language", Year: 2015},
		{Title: "Go Basics", Year: 2022},
	}
	counts := make(map[int]int)
	for _, book := range books {
		counts[book.Year]++
	}
	fmt.Println("Books from 2022:", counts[2022])
}
