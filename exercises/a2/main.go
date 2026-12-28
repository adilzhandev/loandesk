package main

import "fmt"

func main() {
	ids := make(chan int)
	go func() {
		ids <- 42
	}()
	fmt.Println(<-ids)

	snapshot := []int{42, 7, 0, 18, 23, 51}
	more := make(chan int)
	go func() {
		for _, id := range snapshot {
			more <- id
		}
	}()

	for i := range len(snapshot) {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-more)
	}
	fmt.Println()
}
