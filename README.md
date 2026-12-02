# TASK-19: Go Concurrency Exercises

This repository contains three Go programs demonstrating core concurrency concepts—goroutines, `sync.WaitGroup`, `sync.Mutex`, atomic counters, and channels.

## Project Structure

```text
TASK-19/
├── go.mod
├── question1/
│   └── main.go      # Concurrent File Processing System
├── question2/
│   └── main.go      # Concurrent Bank Account Transactions
├── question3/
│   └── main.go      # Concurrent Order Processing System
├── Output/          # Terminal output screenshots
└── README.md
```

## Prerequisites

- Go 1.27+ (verified with `go1.27.3 windows/amd64`)

## How to Run

Run each program from the project root (`c:\BENIEX\TASK-19`):

```powershell
# Question 1
go run ./question1

# Question 2
go run ./question2

# Question 3
go run ./question3
```

---

## Implementations & Outputs

### Question 1: Concurrent File Processing System
**File:** [`question1/main.go`](question1/main.go)

- **What it does:** Simulates concurrent processing of 12 files stored in a slice.
- **Key concepts:** Goroutines, functions (`processFile`), slices, `sync.WaitGroup`, `time.Sleep()`, and `atomic.Int64`.
- **Behavior:** Launches a separate goroutine for each file, logs when processing starts and completes, waits for all goroutines with `sync.WaitGroup`, and prints the total number of files processed (`12`).

**Output Screenshot:**

![Question 1 Output](Output/Screenshot%202026-12-02%20153710.png)

---

### Question 2: Concurrent Bank Account Transactions
**File:** [`question2/main.go`](question2/main.go)

- **What it does:** Simulates 12 concurrent deposits and withdrawals on a shared `BankAccount` (`AccountHolder`, `Balance`).
- **Key concepts:** Structs, methods (`Deposit`, `Withdraw`, `CheckBalance`), goroutines, `sync.Mutex`, and `sync.WaitGroup`.
- **Behavior:** Protects the shared account balance with `sync.Mutex` to prevent race conditions, rejects withdrawals when the balance is insufficient, logs each transaction's amount and status (`SUCCESS` / `FAILED`), and prints the final balance after all transactions complete.

**Output Screenshot:**

![Question 2 Output](Output/Screenshot%202026-12-02%20153732.png)

---

### Question 3: Concurrent Order Processing System
**File:** [`question3/main.go`](question3/main.go)

- **What it does:** Simulates an e-commerce system processing 16 `Order` items (`ID`, `CustomerName`, `ProductName`, `Quantity`, `Status`) concurrently.
- **Key concepts:** Goroutines, channels (`chan Order`), `sync.Mutex`, `sync.WaitGroup`, and structs.
- **Behavior:** Processes each order through four stages (`Order received` → `Payment processing` → `Order confirmation` → `Order completed`), handles simulated failures (`Failed`), protects the shared `completedOrders` counter with `sync.Mutex`, collects results via a buffered channel, and displays the final order summary (`Total orders`, `Successful orders`, `Failed orders`, `Total completed orders`).

**Output Screenshots:**

![Question 3 Output - Part 1](Output/Screenshot%202026-12-02%20153806.png)

![Question 3 Output - Part 2](Output/Screenshot%202026-12-02%20153822.png)
