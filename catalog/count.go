package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}

type Report struct {
	Records   int
	Available int
	Seen      map[int]int
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case jobs <- b:
		case <-done:
			return
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		r := Result{ID: b.ID, Available: b.Available()}
		select {
		case results <- r:
		case <-done:
			return
		}
	}
}

func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic(fmt.Sprintf("catalog: workers must be at least 1, got %d", workers))
	}
	jobs := make(chan Book)
	results := make(chan Result)

	var wg sync.WaitGroup
	wg.Go(func() {
		feed(books, jobs, done)
	})
	for range workers {
		wg.Go(func() {
			worker(jobs, results, done)
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

func Collect(results <-chan Result) Report {
	report := Report{Seen: make(map[int]int)}
	for r := range results {
		report.Records++
		report.Seen[r.ID]++
		if r.Available {
			report.Available++
		}
	}
	return report
}

func (r Report) Verify(books []Book) error {
	for _, b := range books {
		if r.Seen[b.ID] != 1 {
			return fmt.Errorf("book %d has %d results, want 1", b.ID, r.Seen[b.ID])
		}
	}
	if len(r.Seen) != len(books) {
		return fmt.Errorf("report has %d different ids, want %d", len(r.Seen), len(books))
	}
	if r.Records != len(books) {
		return fmt.Errorf("report has %d records, want %d", r.Records, len(books))
	}
	if want := Sequential(books); r.Available != want {
		return fmt.Errorf("report has %d available books, want %d", r.Available, want)
	}
	return nil
}

func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic(fmt.Sprintf("catalog: workers must be at least 1, got %d", workers))
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
