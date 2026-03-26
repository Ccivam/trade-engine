package protocol

import (
	"encoding/binary"

	"trade-engine/types"
)

const OrderMsgSize = 49

const TradeMsgSize = 52

const AckMsgSize = 17

const (
	AckAccepted byte = 0
	AckRejected byte = 1
)

func DecodeOrder(buf []byte) *types.Order {
	return &types.Order{
		OrderID:   binary.LittleEndian.Uint64(buf[0:8]),
		SymbolID:  binary.LittleEndian.Uint32(buf[8:12]),
		Side:      types.Side(buf[12]),
		Price:     int64(binary.LittleEndian.Uint64(buf[13:21])),
		Quantity:  int64(binary.LittleEndian.Uint64(buf[21:29])),
		Timestamp: int64(binary.LittleEndian.Uint64(buf[29:37])),
		ClientID:  binary.LittleEndian.Uint32(buf[37:41]),
	}
}

func EncodeOrder(buf []byte, o *types.Order) {
	binary.LittleEndian.PutUint64(buf[0:8], o.OrderID)
	binary.LittleEndian.PutUint32(buf[8:12], o.SymbolID)
	buf[12] = byte(o.Side)
	binary.LittleEndian.PutUint64(buf[13:21], uint64(o.Price))
	binary.LittleEndian.PutUint64(buf[21:29], uint64(o.Quantity))
	binary.LittleEndian.PutUint64(buf[29:37], uint64(o.Timestamp))
	binary.LittleEndian.PutUint32(buf[37:41], o.ClientID)
	for i := 41; i < OrderMsgSize; i++ {
		buf[i] = 0
	}
}

func EncodeTrade(buf []byte, t *types.Trade) {
	binary.LittleEndian.PutUint64(buf[0:8], t.BuyOrderID)
	binary.LittleEndian.PutUint64(buf[8:16], t.SellOrderID)
	binary.LittleEndian.PutUint32(buf[16:20], t.SymbolID)
	binary.LittleEndian.PutUint64(buf[20:28], uint64(t.Price))
	binary.LittleEndian.PutUint64(buf[28:36], uint64(t.Quantity))
	binary.LittleEndian.PutUint32(buf[36:40], t.BuyClient)
	binary.LittleEndian.PutUint32(buf[40:44], t.SellClient)
	binary.LittleEndian.PutUint64(buf[44:52], t.AggressorSeq)
}

func EncodeAck(buf []byte, status byte, orderID, seqNum uint64) {
	buf[0] = status
	binary.LittleEndian.PutUint64(buf[1:9], orderID)
	binary.LittleEndian.PutUint64(buf[9:17], seqNum)
}
