// Context Package

package main

import (
	"context"
	"fmt"
	"time"
)

func SimulateLongRunningTask(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Context cancelled, task stopped...")
			return
		default:
			fmt.Println("Simulating work...")
			time.Sleep(1 * time.Second)
		}
	}
}

func ProcessOrder(ctx context.Context, orderId int) {
	userId, ok := ctx.Value("userId").(int)
	if !ok {
		fmt.Println("Error: userId not found in context...")
		return
	}

	fmt.Printf("Processing order %d for user %d\n", orderId, userId)
}

func GetUserAndProcessOrder(orderId int) {
	ctx := context.WithValue(context.Background(), "userId", 123)
	ProcessOrder(ctx, orderId)
}

func main() {
	// create a context with a timeout of 5 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // ensure cancellation happens when main exists

	// launch the long-running task in a goroutine
	go SimulateLongRunningTask(ctx)

	// simulate some main thread work for 2 seconds
	time.Sleep(2 * time.Second)

	// cancel context after some time
	fmt.Println("Cancelling context...")
	cancel()

	// wait for the gorountine to finish (although it should be cancelled by now)
	time.Sleep(1 * time.Second)

	GetUserAndProcessOrder(456)
}
