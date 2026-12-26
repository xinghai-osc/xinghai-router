package app

import (
	"bufio"
	"io"
	"net"
	"os"
	"strings"
	"testing"
)

func TestRedisRESPFragmentedFrames(t *testing.T) {
	long := strings.Repeat("雪\x00\r\n", 1024)
	args := []string{"EVAL", long, "1", "", "tail"}
	var wire strings.Builder
	if err := writeCommand(&wire, args...); err != nil {
		t.Fatal(err)
	}
	wantStatus := "雪" + strings.Repeat("x", 64)
	wire.WriteString("+" + wantStatus + "\r\n:-9223372036854775808\r\n:1")
	r := bufio.NewReaderSize(strings.NewReader(wire.String()), 16)
	reply, err := readReply(r)
	items, ok := reply.([]any)
	if err != nil || !ok || len(items) != len(args) {
		t.Fatalf("command reply: %T, %v", reply, err)
	}
	for i, arg := range args {
		if items[i] != arg {
			t.Fatalf("mismatched argument %d", i)
		}
	}
	status, err := readReply(r)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := readReply(r); err != nil || n != int64(-1<<63) {
		t.Fatalf("fragmented integer: %v, %v", n, err)
	}
	if status != wantStatus {
		t.Fatal("status changed after buffer reuse")
	}
	if _, err := readReply(r); err != io.EOF {
		t.Fatalf("truncated integer: %v", err)
	}
}

type redisShortWriter struct{ calls int }

func (w *redisShortWriter) Write(p []byte) (int, error) {
	w.calls++
	return len(p) - 1, nil
}

func TestRedisRESPShortWriteNoReplay(t *testing.T) {
	var w redisShortWriter
	if err := writeCommand(&w, "INCR", "key"); err != io.ErrShortWrite || w.calls != 1 {
		t.Fatalf("short write: err=%v calls=%d", err, w.calls)
	}
}

type redisBenchmarkConn struct{ net.Conn }

func (redisBenchmarkConn) Write(p []byte) (int, error) { return len(p), nil }
func (redisBenchmarkConn) Read(p []byte) (int, error)  { return copy(p, ":1\r\n"), nil }

func BenchmarkRedisExchange(b *testing.B) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"RateLimit", []string{"EVALSHA", strings.Repeat("a", 40), "1", "xh:rl:" + strings.Repeat("b", 36), "60"}},
		{"Lease", []string{"EVAL", concurrencyAcquireScript, "2", "xh:concurrency:{leases}:user:123", "xh:concurrency:{leases}:group:456", "test-token", "30000", "10", "100"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			conn := redisConnection{Conn: redisBenchmarkConn{}, reader: bufio.NewReader(redisBenchmarkConn{})}
			b.ReportAllocs()
			for b.Loop() {
				if reply, err := conn.exchange(tc.args...); err != nil || reply != int64(1) {
					b.Fatalf("reply=%v err=%v", reply, err)
				}
			}
		})
	}
}

func BenchmarkRedisRateLimitAdmission(b *testing.B) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		b.Skip("TEST_REDIS_URL is not set")
	}
	client, err := newRedisLimiter(url, b.N+1)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(client.close)
	key, err := randomID()
	if err != nil {
		b.Fatal(err)
	}
	if _, err := client.tryAllow(key); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if ok, err := client.tryAllow(key); err != nil || !ok {
				b.Errorf("allowed=%v err=%v", ok, err)
				return
			}
		}
	})
}
