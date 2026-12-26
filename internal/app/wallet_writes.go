package app

import (
	"context"
	"sync"
	"time"
)

const (
	reservationWriteParallelism = 5
	walletWriteParallelism      = 2
	walletWriteGrace            = time.Second
)

type walletWriteQueue struct {
	parallelism int
	mu          sync.Mutex
	active      map[string]*walletWriters
}

type walletWriters struct {
	slot chan struct{}
	refs int
}

func (q *walletWriteQueue) acquire(ctx context.Context, userID string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	q.mu.Lock()
	line, busy := q.active[userID]
	if !busy {
		if q.active == nil {
			q.active = make(map[string]*walletWriters)
		}
		q.active[userID] = nil
		q.mu.Unlock()
		return true, nil
	}
	if line == nil {
		limit := q.parallelism
		if limit <= 0 {
			limit = walletWriteParallelism
		}
		line = &walletWriters{slot: make(chan struct{}, limit), refs: 1}
		line.slot <- struct{}{}
		q.active[userID] = line
	}
	line.refs++
	q.mu.Unlock()
	select {
	case line.slot <- struct{}{}:
		return true, nil
	default:
	}
	timer := time.NewTimer(walletWriteGrace)
	defer timer.Stop()
	select {
	case line.slot <- struct{}{}:
		if err := ctx.Err(); err != nil {
			q.release(userID)
			return false, err
		}
		return true, nil
	case <-timer.C:
	case <-ctx.Done():
	}
	q.mu.Lock()
	q.dropLocked(userID, line)
	q.mu.Unlock()
	return false, ctx.Err()
}

func (q *walletWriteQueue) release(userID string) {
	q.mu.Lock()
	line := q.active[userID]
	if line != nil {
		<-line.slot
	}
	q.dropLocked(userID, line)
	q.mu.Unlock()
}

func (q *walletWriteQueue) dropLocked(userID string, line *walletWriters) {
	if line != nil {
		line.refs--
		if line.refs > 0 {
			return
		}
	}
	delete(q.active, userID)
}
