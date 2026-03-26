package network

import (
	"log"
	"net"
	"sync"

	"trade-engine/engine"
	"trade-engine/protocol"
)

type UDPServer struct {
	addr   string
	engine *engine.Engine
	conn   *net.UDPConn
	wg     sync.WaitGroup
	quit   chan struct{}
}

func NewUDPServer(addr string, eng *engine.Engine) *UDPServer {
	return &UDPServer{
		addr:   addr,
		engine: eng,
		quit:   make(chan struct{}),
	}
}

func (s *UDPServer) Start() error {
	udpAddr, err := net.ResolveUDPAddr("udp", s.addr)
	if err != nil {
		return err
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return err
	}

	conn.SetReadBuffer(4 * 1024 * 1024)

	s.conn = conn
	log.Printf("udp: listening on %s", s.addr)

	s.wg.Add(1)
	go s.readLoop()
	return nil
}

func (s *UDPServer) Stop() {
	close(s.quit)
	s.conn.Close()
	s.wg.Wait()
	log.Printf("udp: stopped")
}

func (s *UDPServer) readLoop() {
	defer s.wg.Done()

	buf := make([]byte, protocol.OrderMsgSize)

	for {
		n, _, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				log.Printf("udp: read error: %v", err)
				continue
			}
		}

		if n < protocol.OrderMsgSize {
			continue
		}

		order := protocol.DecodeOrder(buf[:protocol.OrderMsgSize])

		if err := validate(order); err != nil {
			continue
		}

		if err := s.engine.Submit(order); err != nil {
			log.Printf("udp: submit error: %v", err)
		}
	}
}
