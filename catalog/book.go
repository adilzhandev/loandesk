package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err == io.EOF {
		return nil, errors.New("line 1: missing header id,title,loan_days")
	}
	if err != nil {
		return nil, readError(err)
	}
	line, _ := reader.FieldPos(0)
	if line != 1 || strings.Join(header, ",") != "id,title,loan_days" {
		return nil, errors.New("line 1: header must be id,title,loan_days")
	}

	var books []Book
	firstLine := make(map[int]int)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return books, nil
		}
		if err != nil {
			return nil, readError(err)
		}
		line, _ := reader.FieldPos(0)

		book, err := parseBook(row)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if first, ok := firstLine[book.ID]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, book.ID, first)
		}
		firstLine[book.ID] = line
		books = append(books, book)
	}
}

func readError(err error) error {
	var parseErr *csv.ParseError
	if errors.As(err, &parseErr) {
		return fmt.Errorf("line %d: %w", parseErr.Line, parseErr.Err)
	}
	return err
}

func parseBook(row []string) (Book, error) {
	if len(row) != 3 {
		return Book{}, fmt.Errorf("expected 3 fields, got %d", len(row))
	}
	id, err := strconv.Atoi(row[0])
	if err != nil || id < 0 {
		return Book{}, fmt.Errorf("invalid id %q", row[0])
	}
	if strings.TrimSpace(row[1]) == "" {
		return Book{}, errors.New("empty title")
	}
	days, err := strconv.Atoi(row[2])
	if err != nil || days < 0 {
		return Book{}, fmt.Errorf("invalid loan_days %q", row[2])
	}
	return Book{ID: id, Title: row[1], LoanDays: days}, nil
}

func Sequential(books []Book) int {
	count := 0
	for _, b := range books {
		if b.Available() {
			count++
		}
	}
	return count
}
