package main

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestEveryInterval_flakyV1(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var counter atomic.Int32
	EveryInterval(ctx, 1*time.Millisecond, func() {
		counter.Add(1)
	})

	want := 100
	time.Sleep(time.Duration(want) * time.Millisecond)
	if got, want := counter.Load(), int32(want); got != want {
		t.Errorf("counter = %d; want %d", got, want)
	}
}

func TestEveryInterval_flakyV2(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var counter atomic.Int32
	EveryInterval(ctx, 1*time.Second, func() {
		counter.Add(1)
	})

	want := 5
	time.Sleep(time.Duration(want)*time.Second + 500*time.Millisecond)
	if got, want := counter.Load(), int32(want); got != want {
		t.Errorf("counter = %d; want %d", got, want)
	}
}

func TestEveryInterval_synctest_flaky(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var counter atomic.Int32
		EveryInterval(ctx, 1*time.Second, func() {
			counter.Add(1)
		})

		want := 100
		time.Sleep(time.Duration(want) * time.Second)

		if got, want := counter.Load(), int32(want); got != want {
			t.Errorf("counter = %d; want %d", got, want)
		}
	})
}

func TestEveryInterval_synctest_preferred(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var counter atomic.Int32
		EveryInterval(ctx, 1*time.Second, func() {
			counter.Add(1)
		})

		want := 100
		time.Sleep(time.Duration(want) * time.Second)
		synctest.Wait()

		if got, want := counter.Load(), int32(want); got != want {
			t.Errorf("counter = %d; want %d", got, want)
		}
	})
}

func TestEveryInterval_synctest_extraTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var counter atomic.Int32
		EveryInterval(ctx, 1*time.Second, func() {
			counter.Add(1)
		})

		want := 100
		time.Sleep(time.Duration(want)*time.Second + 10*time.Millisecond)

		if got, want := counter.Load(), int32(want); got != want {
			t.Errorf("counter = %d; want %d", got, want)
		}
	})
}
