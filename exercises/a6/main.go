package main

import (
	"fmt"
	"sync"
)

func withMutex() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	totals := make(chan int)
	for range 2 {
		go func() {
			n := 0
			for range 10000 {
				n++
			}
			totals <- n
		}()
	}
	return <-totals + <-totals
}

func main() {
	fmt.Println("mutex:", withMutex())
	fmt.Println("channel:", withChannel())
}
