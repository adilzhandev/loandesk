package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for n := 1; ; n++ {
			select {
			case ch <- n:
			case <-done:
				return
			}
		}
	}()
	return ch
}

func main() {
	done := make(chan struct{})
	numbers := produce(done)

	for range 3 {
		fmt.Println(<-numbers)
	}
	close(done)
	for range numbers {
	}
	fmt.Println("producer stopped")
}
