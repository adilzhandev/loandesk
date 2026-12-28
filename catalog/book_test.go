package catalog

import (
	"slices"
	"strings"
	"testing"
)

func TestLoadCSVValid(t *testing.T) {
	input := "id,title,loan_days\n0,Data Structures Primer,0\n7,Concurrency in Practice,30\n"
	books, err := LoadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	want := []Book{{0, "Data Structures Primer", 0}, {7, "Concurrency in Practice", 30}}
	if !slices.Equal(books, want) {
		t.Fatalf("got %v, want %v", books, want)
	}
}

func TestLoadCSVRejects(t *testing.T) {
	header := "id,title,loan_days\n"
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty input", "", "line 1: missing header"},
		{"wrong header", "id,name,loan_days\n1,A,0\n", "line 1: header"},
		{"id not a number", header + "x,A,0\n", "line 2: invalid id"},
		{"id not whole", header + "1.5,A,0\n", "line 2: invalid id"},
		{"negative id", header + "1,A,0\n-2,B,0\n", "line 3: invalid id"},
		{"empty title", header + "1,,0\n", "line 2: empty title"},
		{"negative loan days", header + "1,A,-1\n", "line 2: invalid loan_days"},
		{"loan days not a number", header + "1,A,x\n", "line 2: invalid loan_days"},
		{"too few fields", header + "1,A\n", "line 2: expected 3 fields, got 2"},
		{"too many fields", header + "1,A,0,9\n", "line 2: expected 3 fields, got 4"},
		{"broken quotes", header + "1,A\"B,0\n", "line 2: "},
		{"duplicate id", header + "7,A,0\n8,B,0\n7,C,0\n", "line 4: duplicate id 7 (first seen on line 2)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(tt.input))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.HasPrefix(err.Error(), tt.want) {
				t.Fatalf("got %q, want prefix %q", err, tt.want)
			}
		})
	}
}
