package network

import (
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"

	"trade-engine/engine"
	"trade-engine/protocol"
)

type TCPServer struct {
	addr     string
	engine   *engine.Engine
	listener net.Listener
	wg       sync.WaitGroup
	quit     chan struct{}
	clients  int64
}

func NewTCPServer(addr string, eng *engine.Engine) *TCPServer {
	return &TCPServer{
		addr:   addr,
		engine: eng,
		quit:   make(chan struct{}),
	}
}

func (s *TCPServer) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.listener = ln
	log.Printf("tcp: listening on %s", s.addr)

	s.wg.Add(1)
	go s.acceptLoop()
	return nil
}

func (s *TCPServer) Stop() {
	close(s.quit)
	s.listener.Close()
	s.wg.Wait()
	log.Printf("tcp: stopped, served %d clients", atomic.LoadInt64(&s.clients))
}

func (s *TCPServer) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				log.Printf("tcp: accept error: %v", err)
				continue
			}
		}
		atomic.AddInt64(&s.clients, 1)
		s.wg.Add(1)
		go s.handleClient(conn)
	}
}

func (s *TCPServer) handleClient(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	if tc, ok := conn.(*net.TCPConn); ok {
		tc.SetNoDelay(true)
		tc.SetReadBuffer(1 << 20)
		tc.SetWriteBuffer(1 << 20)
	}

	remoteAddr := conn.RemoteAddr().String()
	log.Printf("tcp: client connected: %s", remoteAddr)

	readBuf := make([]byte, protocol.OrderMsgSize)
	ackBuf := make([]byte, protocol.AckMsgSize)

	for {
		if _, err := io.ReadFull(conn, readBuf); err != nil {
			if err != io.EOF {
				log.Printf("tcp: read error from %s: %v", remoteAddr, err)
			}
			break
		}

		order := protocol.DecodeOrder(readBuf)

		if err := validate(order); err != nil {
			protocol.EncodeAck(ackBuf, protocol.AckRejected, order.OrderID, 0)
			conn.Write(ackBuf)
			continue
		}

		if err := s.engine.Submit(order); err != nil {
			log.Printf("tcp: submit error: %v", err)
			protocol.EncodeAck(ackBuf, protocol.AckRejected, order.OrderID, 0)
			conn.Write(ackBuf)
			continue
		}

		protocol.EncodeAck(ackBuf, protocol.AckAccepted, order.OrderID, order.SequenceNum)
		conn.Write(ackBuf)
	}

	log.Printf("tcp: client disconnected: %s", remoteAddr)
}
