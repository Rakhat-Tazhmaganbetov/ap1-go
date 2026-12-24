package main

import (
	"flag"
	"fmt"
	"sync"
)

func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res[i] = n * n
		}()
	}
	wg.Wait()
	return res
}

func main() {
	noWait := flag.Bool("no-wait", false, "run only B1 without waiting")
	flag.Parse()
	if *noWait {
		for n := 1; n <= 5; n++ {
			go fmt.Println("hello", n)
		}
		return
	}

	fmt.Println("B1")
	var wg sync.WaitGroup
	for n := 1; n <= 5; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println("hello", n)
		}()
	}
	wg.Wait()

	fmt.Println("B2")
	// Prediction: 10 20 0 false.
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	v, ok := <-ch
	fmt.Println(v, ok)

	fmt.Println("B3")
	buffered := make(chan string, 1)
	buffered <- "ping"
	fmt.Println(<-buffered)

	unbuffered := make(chan string)
	go func() { unbuffered <- "ping" }()
	fmt.Println(<-unbuffered)

	fmt.Println("B4:", squares([]int{4, -2, 0, 3}))
}
