package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"sync"
	"time"

	"batchapp/batch"
)

func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case value, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed")
		}
		return value, nil
	case <-time.After(d):
		return "", errors.New("timeout")
	}
}

func collectTitles(books []batch.Book, racy bool) []string {
	var titles []string
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, b := range books {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if racy {
				// I3: deliberately unsafe version for the race detector.
				titles = append(titles, b.Title)
				return
			}
			mu.Lock()
			titles = append(titles, b.Title)
			mu.Unlock()
		}()
	}
	wg.Wait()
	return titles
}

func matchingYears(books []batch.Book) <-chan int {
	jobs := batch.Jobs(context.Background(), books)
	years := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for book := range jobs {
				if book.Year > 2000 {
					years <- book.Year
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(years)
	}()
	return years
}

func main() {
	racy := flag.Bool("racy", false, "run the unsafe I3 example")
	flag.Parse()
	books := batch.Generate(1000)
	if *racy {
		fmt.Println("I3:", len(collectTitles(books[:20], true)))
		return
	}

	fmt.Println("I1")
	// Prediction: queued 1, full 2, full 3.
	jobs := make(chan int, 1)
	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}

	fmt.Println("I2")
	ch := make(chan string, 1)
	ch <- "first"
	fmt.Println(firstOrTimeout(ch, time.Second))
	fmt.Println(firstOrTimeout(ch, time.Millisecond))

	fmt.Println("I3: titles collected:", len(collectTitles(books, false)))

	counts := make(map[int]int)
	for year := range matchingYears(books) {
		counts[year]++
	}
	fmt.Println("I4:", counts)
}
