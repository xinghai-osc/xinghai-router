package app

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestWalletWriteQueueIsolationAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Service{}
		q := &s.reservationWrites
		ctx := t.Context()
		for range walletWriteParallelism {
			if acquired, err := q.acquire(ctx, "busy"); err != nil || !acquired {
				t.Fatalf("initial admission=%v, err=%v", acquired, err)
			}
		}
		waitCtx, cancel := context.WithCancel(ctx)
		result := make(chan error, 1)
		go func() {
			_, err := q.acquire(waitCtx, "busy")
			result <- err
		}()
		synctest.Wait()
		start := time.Now()
		if ok, err := q.acquire(ctx, "other"); !ok || err != nil {
			t.Fatal("a busy wallet blocked another wallet")
		}
		q.release("other")
		if ok, err := s.settlementWrites.acquire(ctx, "busy"); !ok || err != nil {
			t.Fatal("reservation pressure blocked settlement")
		}
		s.settlementWrites.release("busy")
		cancel()
		if err := <-result; !errors.Is(err, context.Canceled) || time.Since(start) != 0 {
			t.Fatalf("waiter did not cancel immediately: %v", err)
		}
		if ok, err := q.acquire(ctx, "busy"); ok || err != nil || time.Since(start) != walletWriteGrace {
			t.Fatalf("waiter must fall back to PostgreSQL on prolonged contention: %v %v", ok, err)
		}
		time.AfterFunc(time.Millisecond, func() { q.release("busy") })
		if ok, err := q.acquire(ctx, "busy"); !ok || err != nil || time.Since(start) != walletWriteGrace+time.Millisecond {
			t.Fatalf("handoff failed: %v %v", ok, err)
		}
		for range walletWriteParallelism {
			q.release("busy")
		}
		if len(q.active) != 0 || len(s.settlementWrites.active) != 0 {
			t.Fatal("idle wallet entries retained")
		}
	})
}

func TestWalletWriteQueueConcurrent(t *testing.T) {
	q := walletWriteQueue{parallelism: reservationWriteParallelism}
	var wg sync.WaitGroup
	var inFlight atomic.Int32
	start := make(chan struct{})
	for range 64 {
		wg.Go(func() {
			<-start
			for range 100 {
				ok, err := q.acquire(t.Context(), "shared")
				if !ok || err != nil {
					t.Errorf("unexpected admission: %v %v", ok, err)
					return
				}
				if inFlight.Add(1) > reservationWriteParallelism {
					t.Error("wallet parallelism exceeded")
				}
				inFlight.Add(-1)
				q.release("shared")
			}
		})
	}
	close(start)
	wg.Wait()
	if len(q.active) != 0 {
		t.Fatal("wallet queue leaked after concurrent access")
	}
}
