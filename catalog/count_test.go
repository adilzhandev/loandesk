package catalog

import (
	"fmt"
	"testing"
	"testing/synctest"
)

var snapshot = []Book{
	{42, "A", 0}, {7, "B", 30}, {0, "C", 0}, {18, "D", 5}, {23, "E", 0}, {51, "F", 0},
}

func TestCounts(t *testing.T) {
	tests := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{1, "A", 0}, {2, "B", 0}, {3, "C", 0}}, 3},
		{"all on loan", []Book{{1, "A", 5}, {2, "B", 6}, {3, "C", 7}}, 0},
		{"only id 0", []Book{{0, "A", 0}}, 1},
		{"snapshot", snapshot, 4},
	}
	for _, tt := range tests {
		for _, workers := range []int{1, 2, 8} {
			t.Run(fmt.Sprintf("%s/%d workers", tt.name, workers), func(t *testing.T) {
				if got := Sequential(tt.books); got != tt.want {
					t.Errorf("Sequential = %d, want %d", got, tt.want)
				}
				if got := WithMutex(tt.books, workers); got != tt.want {
					t.Errorf("WithMutex = %d, want %d", got, tt.want)
				}
				report := Collect(Run(tt.books, workers, nil))
				if report.Available != tt.want {
					t.Errorf("Available = %d, want %d", report.Available, tt.want)
				}
				if err := report.Verify(tt.books); err != nil {
					t.Error(err)
				}
			})
		}
	}
}

func TestVerifyRejects(t *testing.T) {
	books := []Book{{1, "A", 0}, {2, "B", 0}}
	tests := []struct {
		name   string
		report Report
	}{
		{"missing id", Report{Records: 1, Available: 1, Seen: map[int]int{1: 1}}},
		{"duplicate id", Report{Records: 3, Available: 3, Seen: map[int]int{1: 2, 2: 1}}},
		{"unknown id", Report{Records: 3, Available: 2, Seen: map[int]int{1: 1, 2: 1, 3: 1}}},
		{"wrong available count", Report{Records: 2, Available: 1, Seen: map[int]int{1: 1, 2: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.report.Verify(books) == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestCancelWithoutReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		synctest.Wait()
		close(done)
		synctest.Wait()

		select {
		case _, ok := <-results:
			if ok {
				t.Fatal("got a result after cancellation")
			}
		default:
			t.Fatal("results is not closed")
		}
	})
}

func TestCancelAfterOneResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		<-results
		close(done)
		for range results {
		}
	})
}

func TestPanicsWithoutWorkers(t *testing.T) {
	calls := map[string]func(){
		"Run":       func() { Run(snapshot, 0, nil) },
		"WithMutex": func() { WithMutex(snapshot, 0) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected a panic")
				}
			}()
			call()
		})
	}
}
