package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

type Registry struct {
	// mu protects loans; books never changes after NewRegistry.
	mu    sync.Mutex
	loans map[int]string
	books map[int]Book
}

func NewRegistry(books []Book) *Registry {
	r := &Registry{
		loans: make(map[int]string),
		books: make(map[int]Book),
	}
	for _, b := range books {
		r.books[b.ID] = b
		if !b.Available() {
			r.loans[b.ID] = EarlierLoan
		}
	}
	return r
}

func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	if _, ok := r.loans[id]; ok {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	holder, ok := r.loans[id]
	if !ok || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	holder, ok := r.loans[id]
	return holder, ok
}

func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.books) - len(r.loans)
}

func (r *Registry) Total() int {
	return len(r.books)
}
