package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

type Counts struct {
	After2000  int
	Before1970 int
}

// A1 and A2 share the same pool. Only the timeout demo slows the workers.
func CountChannels(ctx context.Context, books []batch.Book, workers int, slow bool) (Counts, error) {
	jobs := batch.Jobs(ctx, books)
	results := make(chan Counts)
	var wg sync.WaitGroup
	for w := 0; w < max(1, workers); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for book := range jobs {
				if slow {
					time.Sleep(time.Millisecond)
				}
				var result Counts
				switch {
				case book.Year > 2000:
					result.After2000 = 1
				case book.Year < 1970:
					result.Before1970 = 1
				default:
					continue
				}
				select {
				case results <- result:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	var total Counts
	for result := range results {
		total.After2000 += result.After2000
		total.Before1970 += result.Before1970
	}
	return total, ctx.Err()
}

func benchmark() {
	books := batch.Generate(1_000_000)
	start := time.Now()
	seq := batch.CountSequential(books, 2000)
	fmt.Println("sequential:", seq, time.Since(start))

	start = time.Now()
	ch, err := batch.CountChannels(context.Background(), books, 2000, 4)
	if err != nil {
		panic(err)
	}
	fmt.Println("channels:", ch, time.Since(start))

	start = time.Now()
	mu := batch.CountMutex(books, 2000, 4)
	fmt.Println("mutex:", mu, time.Since(start))
	fmt.Println("all equal:", seq == ch && seq == mu)
}

func countLocal(books []batch.Book, after, workers int) int {
	jobs := batch.Jobs(context.Background(), books)
	results := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < max(1, workers); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := 0
			for book := range jobs {
				if book.Year > after {
					local++
				}
			}
			results <- local
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	total := 0
	for n := range results {
		total += n
	}
	return total
}

func main() {
	bench := flag.Bool("bench", false, "run A3 on one million books")
	flag.Parse()
	if *bench {
		benchmark()
		return
	}
	books := batch.Generate(1000)
	ctx := context.Background()
	counts, err := CountChannels(ctx, books, 4, false)
	if err != nil {
		panic(err)
	}
	fmt.Println("A1: after 2000:", counts.After2000, "before 1970:", counts.Before1970)

	before := runtime.NumGoroutine()
	timed, cancel := context.WithTimeout(ctx, time.Microsecond)
	partial, err := CountChannels(timed, books, 4, true)
	cancel()
	time.Sleep(10 * time.Millisecond)
	fmt.Printf("A2: partial count: %+v\n", partial)
	fmt.Println("error:", err)
	fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	local := countLocal(books, 2000, 4)
	fmt.Println("A4: local count:", local, "matches sequential:", local == batch.CountSequential(books, 2000))
}
