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

**A1.** Every goroutine has its own index, so no two of them touch the same `fees[i]`. `main` only looks at the slice after `wg.Wait()`, when all the writes are done.

**A2.** There is only one sender and one receiver, so the IDs come out in the same order they went in. With two workers we don't know who finishes first, so the results can get mixed up.

**A3.** The program crashes with a deadlock. The buffer has room for two values and both places are taken, so the third send waits for someone to receive. But `main` is the only goroutine, and it is the one waiting.

```
fatal error: all goroutines are asleep - deadlock!
```

**A4.** It prints 42 and 7, then stops, because the next ID is 0. But book 0 is a real book here, so we lose it and everything after it. `ok` tells us the channel is closed, the value 0 doesn't.

**A5.** When `done` is closed and `main` is also ready to receive, `select` can pick either case, so one more number may still get through. `main` keeps reading until the channel is closed because that is how it knows the producer has really finished.

**A6.** First three lines of the race report:

```
==================
WARNING: DATA RACE
Read at 0x00c000018128 by goroutine 9:
```

Getting 20000 is just luck. `n++` is really three steps: read, add, write. Say `n` is 5: both workers read 5, both add one, and both write 6. We counted twice, but `n` only went up by one.

## Design answers

1. `feed` closes `jobs`. `results` is closed by the goroutine in `Run` that waits for everyone, and the outcomes channel is closed by the same kind of goroutine in `Simulate`. A worker can't close `results`, because it doesn't know if the others are done. If another worker sends after that, the program panics.

2. If nobody is reading, the workers get stuck on `results <- r` forever. Then `wg.Wait()` never finishes, `results` never closes, and we have leaked goroutines.

3. We stop it halfway, so the count depends on how far it got, and it can be different every time. It would look like a real answer, but it isn't one.

4. It protects the `loans` map. If we checked under one lock and updated under another, two members could both see the book as free in between, and both would take it.

5. My prediction: one more book is free, so 8 instead of 7. Then 8 borrows succeed and 3 × 12 − 8 = 28 fail. With 1 and with 8 workers the output is the same, and these lines are different from before:

   ```
   Sequential 8
   Channel 8
   Mutex 8
   Borrowed 8, rejected 28
   Available after returns 8
   ```

   `Records 12` and `Available after simulation 0` don't change. Inside, 8 workers means more goroutines, a different split of the books and a different order of results. Which member gets which book can also change from run to run. The totals stay the same because the order doesn't matter for adding.
