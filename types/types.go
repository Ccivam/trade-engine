package types

type Side byte

const (
	SideBuy  Side = 0
	SideSell Side = 1
)

func (s Side) String() string {
	if s == SideBuy {
		return "BUY"
	}
	return "SELL"
}

type Order struct {
	SequenceNum uint64
	OrderID     uint64
	SymbolID    uint32
	Side        Side
	Price       int64
	Quantity    int64
	Timestamp   int64
	ClientID    uint32
}

type Trade struct {
	BuyOrderID   uint64
	SellOrderID  uint64
	SymbolID     uint32
	Price        int64
	Quantity     int64
	BuyClient    uint32
	SellClient   uint32
	AggressorSeq uint64
}
