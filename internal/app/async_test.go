package app

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestBackgroundCloseDrainsAcceptedWork(t *testing.T) {
	w := newBackgroundWriter(nil)
	var ran, accepted atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	if !w.submit(func(context.Context) { ran.Add(1) }) {
		t.Fatal("initial task was not accepted")
	}
	accepted.Add(1)
	for range 32 {
		wg.Go(func() {
			<-start
			for range 200 {
				if w.submit(func(context.Context) { ran.Add(1) }) {
					accepted.Add(1)
				}
			}
		})
	}
	close(start)
	w.close()
	wg.Wait()
	if ran.Load() != accepted.Load() || w.submit(func(context.Context) {}) || enqueueBackground(w, w.audits, []any{}) {
		t.Fatalf("accepted=%d ran=%d", accepted.Load(), ran.Load())
	}
}

func TestWalletSettlementQueueGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Service{settlementSlots: make(chan struct{}, 1)}
		start := time.Now()
		if !s.takeSettlementSlot(t.Context()) || time.Since(start) != 0 {
			t.Fatal("uncontended settlement was delayed")
		}
		cancelled, cancel := context.WithCancel(t.Context())
		cancel()
		if s.takeSettlementSlot(cancelled) || time.Since(start) != 0 {
			t.Fatal("canceled waiter did not exit immediately")
		}
		if s.takeSettlementSlot(t.Context()) || time.Since(start) != settlementQueueGrace || len(s.settlementSlots) != 1 {
			t.Fatal("saturated queue did not yield to the database pool after the grace period")
		}
		time.AfterFunc(time.Millisecond, func() { <-s.settlementSlots })
		if !s.takeSettlementSlot(t.Context()) || time.Since(start) != settlementQueueGrace+time.Millisecond {
			t.Fatal("waiter did not take the released slot")
		}
	})
}

func TestChannelTouchCoalescing(t *testing.T) {
	w := &backgroundWriter{tasks: make(chan func(context.Context), 4)}
	s := &Service{background: w, channelTouchCache: newTTLCache[channelTouch, struct{}](time.Minute)}
	for range 100 {
		s.channelSucceeded(t.Context(), 1, "a")
	}
	s.channelSucceeded(t.Context(), 1, "b")
	s.channelFailed(t.Context(), 1, "a", "failed")
	s.channelSucceeded(t.Context(), 1, "a")
	if len(w.tasks) != 4 || w.dropped.Load() != 0 {
		t.Fatalf("queued=%d dropped=%d", len(w.tasks), w.dropped.Load())
	}
	s.channelSucceeded(t.Context(), 2, "a")
	if _, ok := s.channelTouchCache.lookup(channelTouch{2, "a"}); ok || w.dropped.Load() != 1 {
		t.Fatal("a dropped update must not suppress the next success")
	}
}
