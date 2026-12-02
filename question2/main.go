package main

import (
	"fmt"
	"sync"
	"time"
)

// BankAccount represents a bank account with thread-safe balance operations.
type BankAccount struct {
	AccountHolder string
	Balance       float64
	mu            sync.Mutex
}

// Deposit adds a positive amount to the account balance and prints the transaction status.
func (ba *BankAccount) Deposit(id int, amount float64) {
	ba.mu.Lock()
	defer ba.mu.Unlock()

	if amount <= 0 {
		fmt.Printf("[Tx #%02d] Deposit    $%8.2f | Status: FAILED (invalid amount)\n", id, amount)
		return
	}

	ba.Balance += amount
	fmt.Printf("[Tx #%02d] Deposit    $%8.2f | Status: SUCCESS | Balance: $%.2f\n", id, amount, ba.Balance)
}

// Withdraw deducts an amount if the balance is sufficient and prints the transaction status.
func (ba *BankAccount) Withdraw(id int, amount float64) {
	ba.mu.Lock()
	defer ba.mu.Unlock()

	if amount <= 0 {
		fmt.Printf("[Tx #%02d] Withdrawal $%8.2f | Status: FAILED (invalid amount)\n", id, amount)
		return
	}

	if amount > ba.Balance {
		fmt.Printf("[Tx #%02d] Withdrawal $%8.2f | Status: FAILED (insufficient balance: $%.2f)\n", id, amount, ba.Balance)
		return
	}

	ba.Balance -= amount
	fmt.Printf("[Tx #%02d] Withdrawal $%8.2f | Status: SUCCESS | Balance: $%.2f\n", id, amount, ba.Balance)
}

// CheckBalance safely returns the current account balance.
func (ba *BankAccount) CheckBalance() float64 {
	ba.mu.Lock()
	defer ba.mu.Unlock()
	return ba.Balance
}

type transaction struct {
	id     int
	kind   string
	amount float64
}

func main() {
	account := &BankAccount{
		AccountHolder: "Alice Johnson",
		Balance:       500.00,
	}

	fmt.Printf("Account Holder: %s\n", account.AccountHolder)
	fmt.Printf("Initial Balance: $%.2f\n\n", account.CheckBalance())

	transactions := []transaction{
		{id: 1, kind: "deposit", amount: 250.00},
		{id: 2, kind: "withdraw", amount: 150.00},
		{id: 3, kind: "withdraw", amount: 800.00},
		{id: 4, kind: "deposit", amount: 400.00},
		{id: 5, kind: "withdraw", amount: 300.00},
		{id: 6, kind: "deposit", amount: 120.50},
		{id: 7, kind: "withdraw", amount: 950.00},
		{id: 8, kind: "deposit", amount: 500.00},
		{id: 9, kind: "withdraw", amount: 200.00},
		{id: 10, kind: "withdraw", amount: 175.25},
		{id: 11, kind: "deposit", amount: 325.00},
		{id: 12, kind: "withdraw", amount: 600.00},
	}

	var wg sync.WaitGroup

	for _, tx := range transactions {
		wg.Add(1)
		go func(t transaction) {
			defer wg.Done()
			// Small delay to interleave concurrent goroutines
			time.Sleep(time.Duration(t.id%4) * 15 * time.Millisecond)

			if t.kind == "deposit" {
				account.Deposit(t.id, t.amount)
			} else {
				account.Withdraw(t.id, t.amount)
			}
		}(tx)
	}

	wg.Wait()

	fmt.Printf("\nAll %d transactions completed.\n", len(transactions))
	fmt.Printf("Final Account Balance for %s: $%.2f\n", account.AccountHolder, account.CheckBalance())
}
