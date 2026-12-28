package catalog

import (
	"fmt"
	"testing"
)

func TestSimulate(t *testing.T) {
	var ids []int
	for _, b := range snapshot {
		ids = append(ids, b.ID)
	}
	for _, n := range []int{1, 3, 8} {
		t.Run(fmt.Sprintf("%d members", n), func(t *testing.T) {
			var members []string
			for i := range n {
				members = append(members, fmt.Sprintf("member-%d", i+1))
			}
			reg := NewRegistry(snapshot)
			outcomes := Simulate(reg, members, ids)

			holders := make(map[int]string)
			for _, o := range outcomes {
				if o.Err != nil {
					continue
				}
				if first, ok := holders[o.BookID]; ok {
					t.Errorf("book %d lent to %s and %s", o.BookID, first, o.Member)
				}
				holders[o.BookID] = o.Member
			}
			for _, b := range snapshot {
				want := holders[b.ID]
				if !b.Available() {
					want = EarlierLoan
				}
				if got, ok := reg.Holder(b.ID); !ok || got != want {
					t.Errorf("Holder(%d) = %q, want %q", b.ID, got, want)
				}
			}

			s := Summarize(outcomes)
			if s.Borrowed != 4 || s.Rejected != n*len(ids)-4 {
				t.Errorf("borrowed %d, rejected %d", s.Borrowed, s.Rejected)
			}
			total := 0
			for _, count := range s.PerMember {
				total += count
			}
			if total != s.Borrowed {
				t.Errorf("PerMember adds up to %d, want %d", total, s.Borrowed)
			}
		})
	}
}
