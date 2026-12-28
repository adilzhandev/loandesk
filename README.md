# Loan Desk

Concurrency in Go: six small exercises and a command that counts and lends library books.

## How to run

Exercises (`a1` to `a6`):

```bash
go run -race ./exercises/a1
```

Command:

```bash
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 8 -members 5
```

Tests:

```bash
go test -race -count=10 ./...
```

## Output of `go run ./cmd/loandesk`

```
Loaded 12 books from books.csv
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
```

## Part A answers

**A1.** Each goroutine writes only its own element `fees[i]`, and different elements are different memory locations. `main` reads the slice only after `wg.Wait()`, so no read overlaps a write.

**A2.** One goroutine sends the IDs one by one and one goroutine receives them, so they arrive in the order they were sent. With two workers, either one can finish first, so the order of results depends on the scheduler.

**A3.** The program stops with a deadlock. The buffer already holds two values, so the third send blocks, and `main` is the only goroutine, so nobody can receive.

```
fatal error: all goroutines are asleep - deadlock!
```

**A4.** It prints only 42 and 7 and then stops at 0. This is wrong because 0 is a real book ID in this catalog; only `ok == false` means that the channel is closed and empty.

**A5.** If `main` is receiving while `done` is closed, both cases of the `select` are ready and Go picks one at random, so the producer may send again. `main` drains the channel so that it sees it close, which happens only when the producer returns.

**A6.** First three lines of the race report:

```
==================
WARNING: DATA RACE
Read at 0x00c000018128 by goroutine 9:
```

The result 20000 is only luck, because two goroutines change `n` without synchronization. `n++` is a read, an add and a write: worker 1 reads 5, worker 2 reads 5, worker 1 writes 6, worker 2 writes 6. Two increments happened, but `n` grew by one.

## Design answers

1. `feed` closes `jobs`, the coordinator goroutine in `Run` closes `results`, and the coordinator goroutine in `Simulate` closes the outcomes channel. A worker cannot close `results` because other workers may still be sending, and a send on a closed channel panics.

2. If nobody reads `results`, the workers would block forever on `results <- r`. Then `wg.Wait()` would never return, `results` would never be closed, and the goroutines would leak.

3. The cancelled run stops at a random point, so its count is partial and can differ each time. It is not the number of available books, so printing it would be misleading.

4. The mutex protects the `loans` map. If the check and the update used two separate locks, two members could both see that a book is free and then both borrow it.

5. Prediction: 8 books are available instead of 7, so 8 attempts succeed and 3 × 12 − 8 = 28 are rejected. Running with 1 and with 8 workers gives the same output, and these lines change:

   ```
   Sequential 8
   Channel 8
   Mutex 8
   Borrowed 8, rejected 28
   Available after returns 8
   ```

   `Records 12` and `Available after simulation 0` stay the same. Inside the program, the number of goroutines, which worker checks which book, the order of results and which member gets each book can change. The totals do not depend on that order.
