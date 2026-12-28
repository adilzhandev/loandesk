package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/adilzhandev/loandesk/catalog"
)

func main() {
	flags := flag.NewFlagSet("loandesk", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	file := flags.String("file", "books.csv", "catalog file")
	workers := flags.Int("workers", 4, "number of workers")
	members := flags.Int("members", 3, "number of members")

	err := flags.Parse(os.Args[1:])
	if err == flag.ErrHelp {
		flags.SetOutput(os.Stdout)
		flags.PrintDefaults()
		return
	}
	if err == nil {
		err = run(os.Stdout, *file, *workers, *members)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "loandesk:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}

	books, err := load(path)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)

	if err := count(w, books, workers); err != nil {
		return err
	}
	cancelRun(books, workers)
	fmt.Fprintln(w, "Cancelled run stopped")
	return simulate(w, books, members)
}

func load(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	books, err := catalog.LoadCSV(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return books, nil
}

func count(w io.Writer, books []catalog.Book, workers int) error {
	sequential := catalog.Sequential(books)
	report := catalog.Collect(catalog.Run(books, workers, nil))
	mutex := catalog.WithMutex(books, workers)

	if report.Available != sequential || mutex != sequential {
		return fmt.Errorf("counts disagree: sequential %d, channel %d, mutex %d", sequential, report.Available, mutex)
	}
	if err := report.Verify(books); err != nil {
		return err
	}

	fmt.Fprintln(w, "Records", report.Records)
	fmt.Fprintln(w, "Sequential", sequential)
	fmt.Fprintln(w, "Channel", report.Available)
	fmt.Fprintln(w, "Mutex", mutex)
	fmt.Fprintln(w, "Every ID seen once: true")
	return nil
}

func cancelRun(books []catalog.Book, workers int) {
	done := make(chan struct{})
	results := catalog.Run(books, workers, done)
	<-results
	close(done)
	for range results {
	}
}

func simulate(w io.Writer, books []catalog.Book, members int) error {
	var names []string
	for i := range members {
		names = append(names, fmt.Sprintf("member-%d", i+1))
	}
	var ids []int
	for _, b := range books {
		ids = append(ids, b.ID)
	}

	reg := catalog.NewRegistry(books)
	outcomes := catalog.Simulate(reg, names, ids)
	summary := catalog.Summarize(outcomes)
	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(ids))
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", summary.Borrowed, summary.Rejected)
	fmt.Fprintln(w, "Available after simulation", reg.Available())

	for _, o := range outcomes {
		if o.Err != nil {
			continue
		}
		if err := reg.Return(o.BookID, o.Member); err != nil {
			return fmt.Errorf("return book %d: %w", o.BookID, err)
		}
	}
	fmt.Fprintln(w, "Available after returns", reg.Available())
	return nil
}
