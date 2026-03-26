package wal

import (
	"os"
	"testing"

	"trade-engine/types"
)

func TestWALAppendAndReplay(t *testing.T) {
	path := t.TempDir() + "/test.wal"

	w, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 100; i++ {
		order := &types.Order{
			OrderID:  uint64(i + 1),
			SymbolID: uint32(i % 10),
			Side:     types.Side(i % 2),
			Price:    int64(10000 + i),
			Quantity: int64(100),
			ClientID: uint32(i % 5),
		}
		seq, err := w.Append(order)
		if err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
		if seq != uint64(i) {
			t.Fatalf("expected seq %d, got %d", i, seq)
		}
	}
	w.Close()

	var count int
	n, err := Replay(path, func(order *types.Order) error {
		if order.SequenceNum != uint64(count) {
			t.Fatalf("replay: expected seq %d, got %d", count, order.SequenceNum)
		}
		if order.OrderID != uint64(count+1) {
			t.Fatalf("replay: expected orderID %d, got %d", count+1, order.OrderID)
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 100 {
		t.Fatalf("expected 100 replayed, got %d", n)
	}
}

func TestWALReplayNonexistent(t *testing.T) {
	n, err := Replay("/tmp/nonexistent-wal-file-test.wal", func(order *types.Order) error {
		t.Fatal("should not be called")
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil error for nonexistent file, got: %v", err)
	}
	if n != 0 {
		t.Fatalf("expected 0, got %d", n)
	}
}

func TestWALCorruptionDetection(t *testing.T) {
	path := t.TempDir() + "/corrupt.wal"

	w, _ := Open(path)
	w.Append(&types.Order{OrderID: 1, SymbolID: 1, Side: types.SideBuy, Price: 100, Quantity: 10, ClientID: 1})
	w.Close()

	// Corrupt the checksum (last 8 bytes of the entry).
	f, _ := os.OpenFile(path, os.O_RDWR, 0644)
	f.WriteAt([]byte{0xFF, 0xFF, 0xFF, 0xFF}, TotalEntry-4)
	f.Close()

	_, err := Replay(path, func(order *types.Order) error { return nil })
	if err == nil {
		t.Fatal("expected checksum error, got nil")
	}
}

func TestWALSequenceContinuity(t *testing.T) {
	path := t.TempDir() + "/seq.wal"

	w, _ := Open(path)
	for i := 0; i < 50; i++ {
		w.Append(&types.Order{OrderID: uint64(i), SymbolID: 1, Side: types.SideBuy, Price: 100, Quantity: 10})
	}
	w.Close()

	w2, _ := Open(path)
	if w2.SeqNum() != 50 {
		t.Fatalf("expected seqnum 50 after reopen, got %d", w2.SeqNum())
	}
	for i := 50; i < 100; i++ {
		w2.Append(&types.Order{OrderID: uint64(i), SymbolID: 1, Side: types.SideBuy, Price: 100, Quantity: 10})
	}
	w2.Close()

	// Replay all 100.
	n, err := Replay(path, func(order *types.Order) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if n != 100 {
		t.Fatalf("expected 100, got %d", n)
	}
}
