package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistryErrors(t *testing.T) {
	reg := NewRegistry(snapshot)
	check := func(step string, got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Errorf("%s: got %v, want %v", step, got, want)
		}
	}

	check("borrow unknown", reg.Borrow(999, "ann"), ErrNotFound)
	check("return unknown", reg.Return(999, "ann"), ErrNotFound)
	check("borrow earlier loan", reg.Borrow(7, "ann"), ErrOnLoan)
	check("return free book", reg.Return(42, "ann"), ErrNotBorrowed)
	check("borrow", reg.Borrow(42, "ann"), nil)
	check("borrow twice", reg.Borrow(42, "bob"), ErrOnLoan)
	check("return by another member", reg.Return(42, "bob"), ErrNotBorrowed)
	check("return", reg.Return(42, "ann"), nil)
	check("borrow id 0", reg.Borrow(0, "bob"), nil)

	if holder, ok := reg.Holder(7); !ok || holder != EarlierLoan {
		t.Errorf("Holder(7) = %q, %v", holder, ok)
	}
	if _, ok := reg.Holder(42); ok {
		t.Error("book 42 should be free")
	}
	if reg.Available() != 3 || reg.Total() != 6 {
		t.Errorf("Available = %d, Total = %d", reg.Available(), reg.Total())
	}
}

func TestBorrowSameBook(t *testing.T) {
	reg := NewRegistry(snapshot)
	errs := make([]error, 100)

	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			errs[i] = reg.Borrow(42, fmt.Sprintf("member-%d", i))
		})
	}
	wg.Wait()

	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
		} else if !errors.Is(err, ErrOnLoan) {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 {
		t.Fatalf("%d members borrowed the book, want 1", succeeded)
	}
}
