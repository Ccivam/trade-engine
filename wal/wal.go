package wal

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"

	"trade-engine/types"
)

const (
	EntrySize  = 57
	CsumSize   = 8
	TotalEntry = EntrySize + CsumSize
)

type WAL struct {
	mu       sync.Mutex
	file     *os.File
	writer   *bufio.Writer
	seqNum   uint64
	entryBuf [TotalEntry]byte
}

func Open(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("wal: open %s: %w", path, err)
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("wal: stat %s: %w", path, err)
	}

	return &WAL{
		file:   f,
		writer: bufio.NewWriterSize(f, 64*1024),
		seqNum: uint64(info.Size()) / TotalEntry,
	}, nil
}

func (w *WAL) Append(order *types.Order) (uint64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	order.SequenceNum = w.seqNum
	w.seqNum++

	buf := w.entryBuf[:]
	serialize(buf, order)

	if _, err := w.writer.Write(buf[:TotalEntry]); err != nil {
		return 0, fmt.Errorf("wal: write seq=%d: %w", order.SequenceNum, err)
	}
	return order.SequenceNum, nil
}

func (w *WAL) Flush() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.writer.Flush(); err != nil {
		return err
	}
	return w.file.Sync()
}

func (w *WAL) Close() error {
	if err := w.Flush(); err != nil {
		return err
	}
	return w.file.Close()
}

func (w *WAL) SeqNum() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.seqNum
}

type ReplayFunc func(order *types.Order) error

func Replay(path string, fn ReplayFunc) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("wal: replay open: %w", err)
	}
	defer f.Close()

	reader := bufio.NewReaderSize(f, 256*1024)
	var buf [TotalEntry]byte
	var count, expectedSeq uint64

	for {
		if _, err := io.ReadFull(reader, buf[:]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				break
			}
			return count, fmt.Errorf("wal: read at seq=%d: %w", expectedSeq, err)
		}

		if !verifyChecksum(buf[:]) {
			return count, fmt.Errorf("wal: checksum mismatch at seq=%d", expectedSeq)
		}

		order := deserialize(buf[:])
		if order.SequenceNum != expectedSeq {
			return count, fmt.Errorf("wal: sequence gap: expected %d got %d", expectedSeq, order.SequenceNum)
		}

		if err := fn(order); err != nil {
			return count, fmt.Errorf("wal: handler error at seq=%d: %w", order.SequenceNum, err)
		}

		expectedSeq++
		count++
	}
	return count, nil
}

func serialize(buf []byte, o *types.Order) {
	binary.LittleEndian.PutUint64(buf[0:8], o.SequenceNum)
	binary.LittleEndian.PutUint64(buf[8:16], o.OrderID)
	binary.LittleEndian.PutUint32(buf[16:20], o.SymbolID)
	buf[20] = byte(o.Side)
	binary.LittleEndian.PutUint64(buf[21:29], uint64(o.Price))
	binary.LittleEndian.PutUint64(buf[29:37], uint64(o.Quantity))
	binary.LittleEndian.PutUint64(buf[37:45], uint64(o.Timestamp))
	binary.LittleEndian.PutUint32(buf[45:49], o.ClientID)
	for i := 49; i < EntrySize; i++ {
		buf[i] = 0
	}
	binary.LittleEndian.PutUint64(buf[EntrySize:TotalEntry], xorChecksum(buf[:EntrySize]))
}

func deserialize(buf []byte) *types.Order {
	return &types.Order{
		SequenceNum: binary.LittleEndian.Uint64(buf[0:8]),
		OrderID:     binary.LittleEndian.Uint64(buf[8:16]),
		SymbolID:    binary.LittleEndian.Uint32(buf[16:20]),
		Side:        types.Side(buf[20]),
		Price:       int64(binary.LittleEndian.Uint64(buf[21:29])),
		Quantity:    int64(binary.LittleEndian.Uint64(buf[29:37])),
		Timestamp:   int64(binary.LittleEndian.Uint64(buf[37:45])),
		ClientID:    binary.LittleEndian.Uint32(buf[45:49]),
	}
}

func xorChecksum(data []byte) uint64 {
	var cs uint64
	for i := 0; i+8 <= len(data); i += 8 {
		cs ^= binary.LittleEndian.Uint64(data[i : i+8])
	}
	if rem := len(data) % 8; rem > 0 {
		var pad [8]byte
		copy(pad[:], data[len(data)-rem:])
		cs ^= binary.LittleEndian.Uint64(pad[:])
	}
	return cs
}

func verifyChecksum(buf []byte) bool {
	computed := xorChecksum(buf[:EntrySize])
	stored := binary.LittleEndian.Uint64(buf[EntrySize:TotalEntry])
	return computed == stored
}
