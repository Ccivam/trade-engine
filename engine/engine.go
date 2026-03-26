package engine

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"sync/atomic"

	"trade-engine/orderbook"
	"trade-engine/types"
	"trade-engine/wal"
)

type Config struct {
	WALPath    string
	NumWorkers int
	ChanSize   int
	OnTrade    func(trade types.Trade)
}

type worker struct {
	id         int
	ch         chan *types.Order
	books      map[uint32]*orderbook.OrderBook
	onTrade    func(types.Trade)
	tradeCount *int64
	done       chan struct{}
}

type Engine struct {
	cfg        Config
	walLog     *wal.WAL
	workers    []*worker
	numWorkers int
	onTrade    func(types.Trade)

	orderCount int64
	tradeCount int64
}

type BookStats struct {
	SymbolID uint32
	Bids     int
	Asks     int
}

func DefaultConfig(walPath string) Config {
	return Config{
		WALPath:    walPath,
		NumWorkers: 0,
		ChanSize:   128 * 1024,
		OnTrade:    nil,
	}
}

func New(cfg Config) (*Engine, error) {
	nw := cfg.NumWorkers
	if nw <= 0 {
		nw = runtime.NumCPU()
		if nw < 2 {
			nw = 2
		}
	}

	chanSize := cfg.ChanSize
	if chanSize <= 0 {
		chanSize = 128 * 1024
	}

	onTrade := cfg.OnTrade
	if onTrade == nil {
		onTrade = func(types.Trade) {}
	}

	e := &Engine{
		cfg:        cfg,
		numWorkers: nw,
		onTrade:    onTrade,
	}

	e.workers = make([]*worker, nw)
	for i := 0; i < nw; i++ {
		e.workers[i] = newWorker(i, chanSize, onTrade, &e.tradeCount)
	}

	replayCount, err := e.replay()
	if err != nil {
		return nil, fmt.Errorf("engine: replay failed: %w", err)
	}
	if replayCount > 0 {
		log.Printf("engine: replayed %d orders from WAL", replayCount)
	}

	w, err := wal.Open(cfg.WALPath)
	if err != nil {
		return nil, err
	}
	e.walLog = w

	for _, w := range e.workers {
		go w.run()
	}

	log.Printf("engine: started with %d workers, WAL at %s", nw, cfg.WALPath)
	return e, nil
}

func (e *Engine) Submit(order *types.Order) error {
	if _, err := e.walLog.Append(order); err != nil {
		return fmt.Errorf("engine: wal append: %w", err)
	}

	idx := int(order.SymbolID) % e.numWorkers
	e.workers[idx].ch <- order

	atomic.AddInt64(&e.orderCount, 1)
	return nil
}

func (e *Engine) Flush() error {
	return e.walLog.Flush()
}

func (e *Engine) Shutdown() error {
	if err := e.walLog.Flush(); err != nil {
		return err
	}

	for _, w := range e.workers {
		close(w.ch)
	}
	for _, w := range e.workers {
		<-w.done
	}

	return e.walLog.Close()
}

func (e *Engine) Stats() (orders, trades int64) {
	return atomic.LoadInt64(&e.orderCount), atomic.LoadInt64(&e.tradeCount)
}

func (e *Engine) replay() (uint64, error) {
	count, err := wal.Replay(e.cfg.WALPath, func(order *types.Order) error {
		idx := int(order.SymbolID) % e.numWorkers
		w := e.workers[idx]

		book := w.getOrCreateBook(order.SymbolID)
		trades := book.Process(order)

		for _, t := range trades {
			e.onTrade(t)
			atomic.AddInt64(&e.tradeCount, 1)
		}
		atomic.AddInt64(&e.orderCount, 1)
		return nil
	})
	return count, err
}

func newWorker(id, chanSize int, onTrade func(types.Trade), tradeCount *int64) *worker {
	return &worker{
		id:         id,
		ch:         make(chan *types.Order, chanSize),
		books:      make(map[uint32]*orderbook.OrderBook),
		onTrade:    onTrade,
		tradeCount: tradeCount,
		done:       make(chan struct{}),
	}
}

func (w *worker) getOrCreateBook(symbolID uint32) *orderbook.OrderBook {
	book, ok := w.books[symbolID]
	if !ok {
		book = orderbook.New(symbolID)
		w.books[symbolID] = book
	}
	return book
}

func (w *worker) run() {
	for order := range w.ch {
		book := w.getOrCreateBook(order.SymbolID)
		trades := book.Process(order)
		for _, t := range trades {
			w.onTrade(t)
			atomic.AddInt64(w.tradeCount, 1)
		}
	}
	close(w.done)
}

func (e *Engine) GetBookStats() []BookStats {
	var stats []BookStats
	seen := make(map[uint32]bool)
	for _, w := range e.workers {
		for sid, book := range w.books {
			if !seen[sid] {
				seen[sid] = true
				stats = append(stats, BookStats{
					SymbolID: sid,
					Bids:     book.BidDepth(),
					Asks:     book.AskDepth(),
				})
			}
		}
	}
	return stats
}

var OrderPool = sync.Pool{
	New: func() interface{} {
		return &types.Order{}
	},
}
