package app

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	backgroundQueueSize  = 4096
	backgroundWorkers    = 4
	backgroundTaskBudget = 15 * time.Second
)

// backgroundWriter runs best-effort database writes outside the request path. Only work
// that may be lost without affecting correctness belongs here: channel health
// bookkeeping and api-key last-used stamps. Billing and request logs stay synchronous.
type backgroundWriter struct {
	tasks   chan func(context.Context)
	audits  chan []any
	wg      sync.WaitGroup
	dropped atomic.Int64
	mu      sync.RWMutex
	closed  bool
	stop    context.CancelFunc
	once    sync.Once
}

func newBackgroundWriter(db *pgxpool.Pool) *backgroundWriter {
	ctx, cancel := context.WithCancel(context.Background())
	w := &backgroundWriter{tasks: make(chan func(context.Context), backgroundQueueSize), audits: make(chan []any, backgroundQueueSize), stop: cancel}
	for i := 0; i < backgroundWorkers; i++ {
		w.wg.Add(1)
		go w.run(ctx)
	}
	w.wg.Go(func() { w.runAudits(ctx, db) })
	go w.reportDrops(ctx)
	return w
}

func (w *backgroundWriter) run(ctx context.Context) {
	defer w.wg.Done()
	for task := range w.tasks {
		taskCtx, cancel := context.WithTimeout(ctx, backgroundTaskBudget)
		task(taskCtx)
		cancel()
	}
}

func (w *backgroundWriter) reportDrops(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if n := w.dropped.Swap(0); n > 0 {
				log.Printf("background writer dropped %d deferred writes (queue full)", n)
			}
		}
	}
}

// submit queues a task, dropping it when the queue is saturated so a slow database
// never adds latency to or blocks a gateway request.
func (w *backgroundWriter) submit(task func(context.Context)) bool {
	return w != nil && enqueueBackground(w, w.tasks, task)
}

func enqueueBackground[T any](w *backgroundWriter, queue chan T, task T) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.closed {
		return false
	}
	select {
	case queue <- task:
		return true
	default:
		w.dropped.Add(1)
		return false
	}
}

func (w *backgroundWriter) close() {
	if w == nil {
		return
	}
	w.once.Do(func() {
		w.mu.Lock()
		w.closed = true
		close(w.tasks)
		close(w.audits)
		w.mu.Unlock()
		w.wg.Wait()
		w.stop()
	})
}

// detach keeps the values of a request context (request id, tracing) while dropping its
// cancellation, so settlement and logging still complete when a client hangs up.
func detach(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), timeout)
}
