package batch

import (
	"context"
	"fmt"
	"sync"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{ID: i + 1, Title: fmt.Sprintf("Book %d", i+1), Year: 1950 + i%76}
	}
	return books
}

func CountSequential(books []Book, after int) int {
	total := 0
	for _, b := range books {
		if b.Year > after {
			total++
		}
	}
	return total
}

// Jobs has one producer, which closes the channel even on cancellation.
func Jobs(ctx context.Context, books []Book) <-chan Book {
	jobs := make(chan Book)
	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case <-ctx.Done():
				return
			case jobs <- b:
			}
		}
	}()
	return jobs
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	jobs := Jobs(ctx, books)
	results := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < max(workers, 1); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}

func CountMutex(books []Book, after, workers int) int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	workers = max(1, workers)
	size := (len(books) + workers - 1) / workers
	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []Book) {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}
