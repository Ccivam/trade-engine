package network

import (
	"log"
	"net"
	"sync"

	"trade-engine/protocol"
	"trade-engine/types"
)

type TradeBroadcaster struct {
	addr string
	conn *net.UDPConn
	mu   sync.Mutex
	buf  [protocol.TradeMsgSize]byte
}

func NewTradeBroadcaster(addr string) (*TradeBroadcaster, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, err
	}

	log.Printf("broadcast: sending trades to %s", addr)
	return &TradeBroadcaster{addr: addr, conn: conn}, nil
}

func (b *TradeBroadcaster) Broadcast(trade types.Trade) {
	b.mu.Lock()
	protocol.EncodeTrade(b.buf[:], &trade)
	b.conn.Write(b.buf[:])
	b.mu.Unlock()
}

func (b *TradeBroadcaster) Close() error {
	return b.conn.Close()
}
