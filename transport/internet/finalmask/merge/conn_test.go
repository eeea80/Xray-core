package merge

import (
	"net"
	"sync"
	"testing"
	"time"
)

// fakeConn records writes; only Write/Close are exercised by mergeConn.
type fakeConn struct {
	net.Conn
	mu     sync.Mutex
	writes [][]byte
	closed bool
}

func (f *fakeConn) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes = append(f.writes, append([]byte(nil), p...))
	return len(p), nil
}

func (f *fakeConn) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *fakeConn) snapshot() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]byte, len(f.writes))
	copy(out, f.writes)
	return out
}

func TestMergeCoalescesWrites(t *testing.T) {
	raw := &fakeConn{}
	c := newMergeConn(raw, 100, 16384, 40*time.Millisecond)

	if _, err := c.Write([]byte("a")); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("b")); err != nil {
		t.Fatal(err)
	}
	// Nothing must be sent before the idle timer fires.
	if got := raw.snapshot(); len(got) != 0 {
		t.Fatalf("writes before timer: %q", got)
	}
	time.Sleep(150 * time.Millisecond)
	got := raw.snapshot()
	if len(got) != 1 || string(got[0]) != "ab" {
		t.Fatalf("want one coalesced write %q, got %q", "ab", got)
	}
}

func TestMergeTimesBudget(t *testing.T) {
	raw := &fakeConn{}
	c := newMergeConn(raw, 1, 16384, 20*time.Millisecond)

	if _, err := c.Write([]byte("a")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond) // first flush spends the budget
	if _, err := c.Write([]byte("b")); err != nil {
		t.Fatal(err)
	}
	got := raw.snapshot()
	if len(got) != 2 || string(got[0]) != "a" || string(got[1]) != "b" {
		t.Fatalf("want [a b] (second write pass-through), got %q", got)
	}
}

func TestMergeMaxBytesFlush(t *testing.T) {
	raw := &fakeConn{}
	c := newMergeConn(raw, 100, 4, time.Hour)

	if _, err := c.Write([]byte("ab")); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("cd")); err != nil {
		t.Fatal(err)
	}
	got := raw.snapshot()
	if len(got) != 1 || string(got[0]) != "abcd" {
		t.Fatalf("want immediate flush %q, got %q", "abcd", got)
	}
}

func TestMergeCloseFlushes(t *testing.T) {
	raw := &fakeConn{}
	c := newMergeConn(raw, 100, 16384, time.Hour)

	if _, err := c.Write([]byte("tail")); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	got := raw.snapshot()
	if len(got) != 1 || string(got[0]) != "tail" {
		t.Fatalf("want flush on close %q, got %q", "tail", got)
	}
	if !raw.closed {
		t.Fatal("underlying conn not closed")
	}
}
