package main

import (
	"context"
	"fmt"
	"time"
)

// EveryInterval is a funciton that can be used to run a function every set
// interval. For instance, it might be used to check the health of a service
// every 1 minute.
func EveryInterval(ctx context.Context, interval time.Duration, work func()) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				// Context is done, so we exit
				return
			case <-ticker.C:
				work()
			}
		}
	}()
}

// example usage
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	url := "https://httpbin.org/status/200"

	EveryInterval(ctx, 400*time.Millisecond, func() {
		fmt.Println("Pretend to check the URL", url)
	})

	//Run indefinitely
	select {}
}

// EveryInterval with a Ticker interface

func EveryIntervalWithTicker(ctx context.Context, ticker Ticker, work func()) {
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				// Context is done, so we exit
				return
			case <-ticker.C():
				work()
			}
		}
	}()
}

type Ticker interface {
	Stop()
	C() <-chan time.Time
}

type RealTicker struct {
	*time.Ticker
}

func (t *RealTicker) Stop() {
	t.Ticker.Stop()
}

func (t *RealTicker) C() <-chan time.Time {
	return t.Ticker.C
}
