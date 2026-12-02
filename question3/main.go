package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Order represents an e-commerce order and its current processing status.
type Order struct {
	ID           int
	CustomerName string
	ProductName  string
	Quantity     int
	Status       string
}

func processOrder(order Order, results chan<- Order, completedOrders *int, mu *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	// Stage 1: Order received
	order.Status = "Order received"
	fmt.Printf("[Order #%02d] %-16s | %-18s (x%d) -> %s\n",
		order.ID, order.CustomerName, order.ProductName, order.Quantity, order.Status)
	time.Sleep(time.Duration(50+rand.IntN(100)) * time.Millisecond)

	// Stage 2: Payment processing
	order.Status = "Payment processing"
	fmt.Printf("[Order #%02d] -> %s\n", order.ID, order.Status)
	time.Sleep(time.Duration(80+rand.IntN(120)) * time.Millisecond)

	// Simulate payment failure for invalid quantity or occasional payment decline
	if order.Quantity <= 0 || order.ID%6 == 0 {
		order.Status = "Failed"
		fmt.Printf("[Order #%02d] -> %s (payment declined or invalid quantity)\n", order.ID, order.Status)
		results <- order
		return
	}

	// Stage 3: Order confirmation
	order.Status = "Order confirmation"
	fmt.Printf("[Order #%02d] -> %s\n", order.ID, order.Status)
	time.Sleep(time.Duration(50+rand.IntN(100)) * time.Millisecond)

	// Stage 4: Order completed
	order.Status = "Order completed"
	fmt.Printf("[Order #%02d] -> %s\n", order.ID, order.Status)

	mu.Lock()
	*completedOrders++
	mu.Unlock()

	results <- order
}

func main() {
	orders := []Order{
		{ID: 1, CustomerName: "Alice", ProductName: "Wireless Mouse", Quantity: 2},
		{ID: 2, CustomerName: "Bob", ProductName: "Mechanical Keyboard", Quantity: 1},
		{ID: 3, CustomerName: "Charlie", ProductName: "USB-C Hub", Quantity: 3},
		{ID: 4, CustomerName: "Diana", ProductName: "27-inch Monitor", Quantity: 1},
		{ID: 5, CustomerName: "Ethan", ProductName: "Laptop Stand", Quantity: 2},
		{ID: 6, CustomerName: "Fiona", ProductName: "Webcam HD", Quantity: 1},
		{ID: 7, CustomerName: "George", ProductName: "Noise-Canceling Headphones", Quantity: 1},
		{ID: 8, CustomerName: "Hannah", ProductName: "Desk Mat", Quantity: 4},
		{ID: 9, CustomerName: "Ivan", ProductName: "External SSD 1TB", Quantity: 2},
		{ID: 10, CustomerName: "Julia", ProductName: "HDMI Cable", Quantity: 0},
		{ID: 11, CustomerName: "Kevin", ProductName: "Ergonomic Chair", Quantity: 1},
		{ID: 12, CustomerName: "Laura", ProductName: "LED Desk Lamp", Quantity: 2},
		{ID: 13, CustomerName: "Michael", ProductName: "Bluetooth Speaker", Quantity: 1},
		{ID: 14, CustomerName: "Nina", ProductName: "Phone Charger", Quantity: 3},
		{ID: 15, CustomerName: "Oscar", ProductName: "Microphone Arm", Quantity: 1},
		{ID: 16, CustomerName: "Paula", ProductName: "Graphics Tablet", Quantity: 1},
	}

	results := make(chan Order, len(orders))
	var wg sync.WaitGroup
	var mu sync.Mutex
	completedOrders := 0

	fmt.Printf("Processing %d orders concurrently...\n\n", len(orders))

	for _, order := range orders {
		wg.Add(1)
		go processOrder(order, results, &completedOrders, &mu, &wg)
	}

	wg.Wait()
	close(results)

	successfulOrders := 0
	failedOrders := 0

	for res := range results {
		if res.Status == "Order completed" {
			successfulOrders++
		} else {
			failedOrders++
		}
	}

	fmt.Println("\n========== FINAL ORDER SUMMARY ==========")
	fmt.Printf("Total orders:           %d\n", len(orders))
	fmt.Printf("Successful orders:      %d\n", successfulOrders)
	fmt.Printf("Failed orders:          %d\n", failedOrders)
	fmt.Printf("Total completed orders: %d\n", completedOrders)
	fmt.Println("=========================================")
}
