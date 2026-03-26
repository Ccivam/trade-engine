package orderbook

import (
	"testing"

	"trade-engine/types"
)

func TestBasicMatch(t *testing.T) {
	book := New(1)

	trades := book.Process(&types.Order{
		SequenceNum: 0, OrderID: 1, SymbolID: 1, Side: types.SideSell, Price: 15000, Quantity: 100, ClientID: 10,
	})
	if len(trades) != 0 {
		t.Fatal("expected no trades on first sell")
	}
	if book.AskDepth() != 1 {
		t.Fatal("expected 1 ask resting")
	}

	trades = book.Process(&types.Order{
		SequenceNum: 1, OrderID: 2, SymbolID: 1, Side: types.SideBuy, Price: 15000, Quantity: 60, ClientID: 11,
	})
	if len(trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].Quantity != 60 {
		t.Fatalf("expected fill qty 60, got %d", trades[0].Quantity)
	}
	if trades[0].Price != 15000 {
		t.Fatalf("expected trade at 15000, got %d", trades[0].Price)
	}
	if book.AskDepth() != 1 {
		t.Fatal("expected 1 ask still resting with remainder")
	}
}

func TestPricePriority(t *testing.T) {
	book := New(1)

	book.Process(&types.Order{SequenceNum: 0, OrderID: 1, Side: types.SideSell, Price: 15000, Quantity: 50, ClientID: 10})
	book.Process(&types.Order{SequenceNum: 1, OrderID: 2, Side: types.SideSell, Price: 14900, Quantity: 50, ClientID: 11})

	trades := book.Process(&types.Order{SequenceNum: 2, OrderID: 3, Side: types.SideBuy, Price: 15000, Quantity: 30, ClientID: 12})
	if len(trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].SellOrderID != 2 {
		t.Fatalf("expected to match against order 2 (cheaper), got order %d", trades[0].SellOrderID)
	}
	if trades[0].Price != 14900 {
		t.Fatalf("expected trade at 14900, got %d", trades[0].Price)
	}
}

func TestTimePriority(t *testing.T) {
	book := New(1)

	book.Process(&types.Order{SequenceNum: 0, OrderID: 1, Side: types.SideSell, Price: 15000, Quantity: 50, ClientID: 10})
	book.Process(&types.Order{SequenceNum: 1, OrderID: 2, Side: types.SideSell, Price: 15000, Quantity: 50, ClientID: 11})

	trades := book.Process(&types.Order{SequenceNum: 2, OrderID: 3, Side: types.SideBuy, Price: 15000, Quantity: 30, ClientID: 12})
	if trades[0].SellOrderID != 1 {
		t.Fatalf("expected to match order 1 first (time priority), got order %d", trades[0].SellOrderID)
	}
}

func TestPartialFill(t *testing.T) {
	book := New(1)

	book.Process(&types.Order{SequenceNum: 0, OrderID: 1, Side: types.SideSell, Price: 15000, Quantity: 50, ClientID: 10})

	trades := book.Process(&types.Order{SequenceNum: 1, OrderID: 2, Side: types.SideBuy, Price: 15000, Quantity: 80, ClientID: 11})
	if len(trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].Quantity != 50 {
		t.Fatalf("expected fill 50, got %d", trades[0].Quantity)
	}
	if book.BidDepth() != 1 {
		t.Fatal("expected 30 remaining on bid side")
	}
	if book.AskDepth() != 0 {
		t.Fatal("expected ask side empty")
	}
}

func TestMultipleFills(t *testing.T) {
	book := New(1)

	book.Process(&types.Order{SequenceNum: 0, OrderID: 1, Side: types.SideSell, Price: 14900, Quantity: 30, ClientID: 10})
	book.Process(&types.Order{SequenceNum: 1, OrderID: 2, Side: types.SideSell, Price: 15000, Quantity: 40, ClientID: 11})
	book.Process(&types.Order{SequenceNum: 2, OrderID: 3, Side: types.SideSell, Price: 15100, Quantity: 50, ClientID: 12})

	trades := book.Process(&types.Order{SequenceNum: 3, OrderID: 4, Side: types.SideBuy, Price: 15100, Quantity: 120, ClientID: 13})
	if len(trades) != 3 {
		t.Fatalf("expected 3 trades, got %d", len(trades))
	}
	if trades[0].Price != 14900 || trades[0].Quantity != 30 {
		t.Fatalf("trade 0: expected 14900x30, got %dx%d", trades[0].Price, trades[0].Quantity)
	}
	if trades[1].Price != 15000 || trades[1].Quantity != 40 {
		t.Fatalf("trade 1: expected 15000x40, got %dx%d", trades[1].Price, trades[1].Quantity)
	}
	if trades[2].Price != 15100 || trades[2].Quantity != 50 {
		t.Fatalf("trade 2: expected 15100x50, got %dx%d", trades[2].Price, trades[2].Quantity)
	}
	if book.BidDepth() != 0 || book.AskDepth() != 0 {
		t.Fatal("expected both sides empty")
	}
}

func TestNoMatchWhenPricesDontCross(t *testing.T) {
	book := New(1)

	book.Process(&types.Order{SequenceNum: 0, OrderID: 1, Side: types.SideSell, Price: 15000, Quantity: 50, ClientID: 10})

	trades := book.Process(&types.Order{SequenceNum: 1, OrderID: 2, Side: types.SideBuy, Price: 14900, Quantity: 50, ClientID: 11})
	if len(trades) != 0 {
		t.Fatal("expected no trades when prices don't cross")
	}
	if book.BidDepth() != 1 || book.AskDepth() != 1 {
		t.Fatal("both orders should be resting")
	}
}

func TestDeterministicReplay(t *testing.T) {
	orders := []*types.Order{
		{SequenceNum: 0, OrderID: 1, Side: types.SideSell, Price: 15000, Quantity: 100, ClientID: 10},
		{SequenceNum: 1, OrderID: 2, Side: types.SideSell, Price: 14900, Quantity: 50, ClientID: 11},
		{SequenceNum: 2, OrderID: 3, Side: types.SideBuy, Price: 15000, Quantity: 120, ClientID: 12},
		{SequenceNum: 3, OrderID: 4, Side: types.SideBuy, Price: 14800, Quantity: 60, ClientID: 13},
		{SequenceNum: 4, OrderID: 5, Side: types.SideBuy, Price: 15100, Quantity: 30, ClientID: 14},
	}

	run := func() []types.Trade {
		book := New(1)
		var all []types.Trade
		for _, o := range orders {
			cpy := *o
			trades := book.Process(&cpy)
			all = append(all, trades...)
		}
		return all
	}

	trades1 := run()
	trades2 := run()

	if len(trades1) != len(trades2) {
		t.Fatalf("different trade counts: %d vs %d", len(trades1), len(trades2))
	}
	for i := range trades1 {
		a, b := trades1[i], trades2[i]
		if a.BuyOrderID != b.BuyOrderID || a.SellOrderID != b.SellOrderID ||
			a.Price != b.Price || a.Quantity != b.Quantity {
			t.Fatalf("trade %d differs:\n  run1: buy=%d sell=%d price=%d qty=%d\n  run2: buy=%d sell=%d price=%d qty=%d",
				i, a.BuyOrderID, a.SellOrderID, a.Price, a.Quantity,
				b.BuyOrderID, b.SellOrderID, b.Price, b.Quantity)
		}
	}
}
