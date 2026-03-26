package orderbook

import (
	"container/heap"

	"trade-engine/types"
)

type OrderBook struct {
	SymbolID uint32
	bids     bidHeap
	asks     askHeap
}

func New(symbolID uint32) *OrderBook {
	ob := &OrderBook{SymbolID: symbolID}
	heap.Init(&ob.bids)
	heap.Init(&ob.asks)
	return ob
}

func (ob *OrderBook) Process(order *types.Order) []types.Trade {
	if order.Side == types.SideBuy {
		return ob.matchBuy(order)
	}
	return ob.matchSell(order)
}

func (ob *OrderBook) matchBuy(incoming *types.Order) []types.Trade {
	var trades []types.Trade
	remaining := incoming.Quantity

	for ob.asks.Len() > 0 && remaining > 0 {
		best := ob.asks[0]
		if incoming.Price < best.Price {
			break
		}
		fill := min64(remaining, best.Quantity)
		trades = append(trades, types.Trade{
			BuyOrderID:   incoming.OrderID,
			SellOrderID:  best.OrderID,
			SymbolID:     ob.SymbolID,
			Price:        best.Price,
			Quantity:     fill,
			BuyClient:    incoming.ClientID,
			SellClient:   best.ClientID,
			AggressorSeq: incoming.SequenceNum,
		})
		remaining -= fill
		best.Quantity -= fill
		if best.Quantity == 0 {
			heap.Pop(&ob.asks)
		}
	}

	if remaining > 0 {
		heap.Push(&ob.bids, &restingOrder{
			SequenceNum: incoming.SequenceNum,
			OrderID:     incoming.OrderID,
			Price:       incoming.Price,
			Quantity:    remaining,
			ClientID:    incoming.ClientID,
		})
	}
	return trades
}

func (ob *OrderBook) matchSell(incoming *types.Order) []types.Trade {
	var trades []types.Trade
	remaining := incoming.Quantity

	for ob.bids.Len() > 0 && remaining > 0 {
		best := ob.bids[0]
		if incoming.Price > best.Price {
			break
		}
		fill := min64(remaining, best.Quantity)
		trades = append(trades, types.Trade{
			BuyOrderID:   best.OrderID,
			SellOrderID:  incoming.OrderID,
			SymbolID:     ob.SymbolID,
			Price:        best.Price,
			Quantity:     fill,
			BuyClient:    best.ClientID,
			SellClient:   incoming.ClientID,
			AggressorSeq: incoming.SequenceNum,
		})
		remaining -= fill
		best.Quantity -= fill
		if best.Quantity == 0 {
			heap.Pop(&ob.bids)
		}
	}

	if remaining > 0 {
		heap.Push(&ob.asks, &restingOrder{
			SequenceNum: incoming.SequenceNum,
			OrderID:     incoming.OrderID,
			Price:       incoming.Price,
			Quantity:    remaining,
			ClientID:    incoming.ClientID,
		})
	}
	return trades
}

func (ob *OrderBook) BidDepth() int { return ob.bids.Len() }

func (ob *OrderBook) AskDepth() int { return ob.asks.Len() }

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

type restingOrder struct {
	SequenceNum uint64
	OrderID     uint64
	Price       int64
	Quantity    int64
	ClientID    uint32
	index       int
}

type bidHeap []*restingOrder

func (h bidHeap) Len() int { return len(h) }
func (h bidHeap) Less(i, j int) bool {
	if h[i].Price != h[j].Price {
		return h[i].Price > h[j].Price
	}
	return h[i].SequenceNum < h[j].SequenceNum
}
func (h bidHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}
func (h *bidHeap) Push(x interface{}) {
	o := x.(*restingOrder)
	o.index = len(*h)
	*h = append(*h, o)
}
func (h *bidHeap) Pop() interface{} {
	old := *h
	n := len(old)
	o := old[n-1]
	old[n-1] = nil
	o.index = -1
	*h = old[:n-1]
	return o
}

type askHeap []*restingOrder

func (h askHeap) Len() int { return len(h) }
func (h askHeap) Less(i, j int) bool {
	if h[i].Price != h[j].Price {
		return h[i].Price < h[j].Price
	}
	return h[i].SequenceNum < h[j].SequenceNum
}
func (h askHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}
func (h *askHeap) Push(x interface{}) {
	o := x.(*restingOrder)
	o.index = len(*h)
	*h = append(*h, o)
}
func (h *askHeap) Pop() interface{} {
	old := *h
	n := len(old)
	o := old[n-1]
	old[n-1] = nil
	o.index = -1
	*h = old[:n-1]
	return o
}
