package protocol

import (
	"testing"

	"trade-engine/types"
)

func TestOrderRoundTrip(t *testing.T) {
	original := &types.Order{
		OrderID:   12345,
		SymbolID:  42,
		Side:      types.SideSell,
		Price:     250075,
		Quantity:  500,
		Timestamp: 1711468800000000000,
		ClientID:  99,
	}

	buf := make([]byte, OrderMsgSize)
	EncodeOrder(buf, original)
	decoded := DecodeOrder(buf)

	if decoded.OrderID != original.OrderID {
		t.Fatalf("OrderID: got %d, want %d", decoded.OrderID, original.OrderID)
	}
	if decoded.SymbolID != original.SymbolID {
		t.Fatalf("SymbolID: got %d, want %d", decoded.SymbolID, original.SymbolID)
	}
	if decoded.Side != original.Side {
		t.Fatalf("Side: got %d, want %d", decoded.Side, original.Side)
	}
	if decoded.Price != original.Price {
		t.Fatalf("Price: got %d, want %d", decoded.Price, original.Price)
	}
	if decoded.Quantity != original.Quantity {
		t.Fatalf("Quantity: got %d, want %d", decoded.Quantity, original.Quantity)
	}
	if decoded.Timestamp != original.Timestamp {
		t.Fatalf("Timestamp: got %d, want %d", decoded.Timestamp, original.Timestamp)
	}
	if decoded.ClientID != original.ClientID {
		t.Fatalf("ClientID: got %d, want %d", decoded.ClientID, original.ClientID)
	}
}

func TestTradeRoundTrip(t *testing.T) {
	original := &types.Trade{
		BuyOrderID:   100,
		SellOrderID:  200,
		SymbolID:     42,
		Price:        150025,
		Quantity:     75,
		BuyClient:    10,
		SellClient:   20,
		AggressorSeq: 999,
	}

	buf := make([]byte, TradeMsgSize)
	EncodeTrade(buf, original)

	// Manually decode to verify.
	decoded := &types.Trade{}
	decoded.BuyOrderID = le64(buf[0:8])
	decoded.SellOrderID = le64(buf[8:16])
	decoded.SymbolID = le32(buf[16:20])
	decoded.Price = int64(le64(buf[20:28]))
	decoded.Quantity = int64(le64(buf[28:36]))
	decoded.BuyClient = le32(buf[36:40])
	decoded.SellClient = le32(buf[40:44])
	decoded.AggressorSeq = le64(buf[44:52])

	if decoded.BuyOrderID != original.BuyOrderID ||
		decoded.SellOrderID != original.SellOrderID ||
		decoded.Price != original.Price ||
		decoded.Quantity != original.Quantity {
		t.Fatal("trade round-trip mismatch")
	}
}

func TestAckEncode(t *testing.T) {
	buf := make([]byte, AckMsgSize)
	EncodeAck(buf, AckAccepted, 12345, 67)

	if buf[0] != AckAccepted {
		t.Fatal("status mismatch")
	}
	if le64(buf[1:9]) != 12345 {
		t.Fatal("orderID mismatch")
	}
	if le64(buf[9:17]) != 67 {
		t.Fatal("seqNum mismatch")
	}
}

func le64(b []byte) uint64 {
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func le32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}
