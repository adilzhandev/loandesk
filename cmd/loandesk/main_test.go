package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const path = "../../books.csv"

const want = `Loaded 12 books from ../../books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
`

func TestRunSameOutput(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		var out bytes.Buffer
		if err := run(&out, path, workers, 3); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("%d workers:\n%s\nwant:\n%s", workers, out.String(), want)
		}
	}
}

func TestRunErrors(t *testing.T) {
	dup := filepath.Join(t.TempDir(), "dup.csv")
	data := "id,title,loan_days\n7,A,0\n8,B,0\n7,C,0\n"
	if err := os.WriteFile(dup, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		path    string
		workers int
		members int
		want    string
	}{
		{"no workers", path, 0, 3, "-workers must be at least 1, got 0"},
		{"no members", path, 4, 0, "-members must be at least 1, got 0"},
		{"missing file", "missing.csv", 4, 3, "missing.csv"},
		{"duplicate id", dup, 4, 3, "dup.csv: line 4: duplicate id 7 (first seen on line 2)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := run(io.Discard, tt.path, tt.workers, tt.members)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
		})
	}
}
