package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"trade-engine/protocol"
	"trade-engine/types"
)

func main() {
	addr := flag.String("addr", "localhost:9001", "Server address")
	count := flag.Int("n", 1000000, "Total orders to send")
	clients := flag.Int("clients", 8, "Concurrent TCP connections")
	symbols := flag.Int("symbols", 100, "Number of symbols")
	useUDP := flag.Bool("udp", false, "Use UDP instead of TCP (fire-and-forget, even faster)")
	udpAddr := flag.String("udp-addr", "localhost:9002", "UDP server address")
	flag.Parse()

	log.Printf("=== Load generator: %d orders, %d clients, %d symbols ===", *count, *clients, *symbols)

	if *useUDP {
		runUDP(*udpAddr, *count, *clients, *symbols)
	} else {
		runTCP(*addr, *count, *clients, *symbols)
	}
}

func runTCP(addr string, total, numClients, numSymbols int) {
	perClient := total / numClients
	var totalSent int64
	var totalAcks int64

	start := time.Now()
	var wg sync.WaitGroup

	for c := 0; c < numClients; c++ {
		wg.Add(1)
		go func(clientNum int) {
			defer wg.Done()

			conn, err := net.Dial("tcp", addr)
			if err != nil {
				log.Printf("client %d: connect failed: %v", clientNum, err)
				return
			}
			defer conn.Close()

			if tc, ok := conn.(*net.TCPConn); ok {
				tc.SetNoDelay(true)
				tc.SetWriteBuffer(1 << 20)
				tc.SetReadBuffer(1 << 20)
			}

			rng := rand.New(rand.NewSource(int64(clientNum) * 12345))
			basePrices := make([]int64, numSymbols)
			for i := range basePrices {
				basePrices[i] = 10000 + int64(rng.Intn(40000))
			}

			ackDone := make(chan struct{})
			go func() {
				ackBuf := make([]byte, protocol.AckMsgSize)
				for i := 0; i < perClient; i++ {
					if _, err := io.ReadFull(conn, ackBuf); err != nil {
						break
					}
					atomic.AddInt64(&totalAcks, 1)
				}
				close(ackDone)
			}()

			sendBuf := make([]byte, protocol.OrderMsgSize)
			for i := 0; i < perClient; i++ {
				sym := uint32(rng.Intn(numSymbols))
				base := basePrices[sym]
				spread := base / 50
				price := base - spread + int64(rng.Intn(int(2*spread+1)))

				order := &types.Order{
					OrderID:   uint64(clientNum*10000000 + i),
					SymbolID:  sym,
					Side:      types.Side(rng.Intn(2)),
					Price:     price,
					Quantity:  int64(1 + rng.Intn(1000)),
					Timestamp: time.Now().UnixNano(),
					ClientID:  uint32(clientNum),
				}

				protocol.EncodeOrder(sendBuf, order)
				if _, err := conn.Write(sendBuf); err != nil {
					log.Printf("client %d: write error at order %d: %v", clientNum, i, err)
					break
				}
				atomic.AddInt64(&totalSent, 1)
			}

			<-ackDone
		}(c)
	}

	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				sent := atomic.LoadInt64(&totalSent)
				acks := atomic.LoadInt64(&totalAcks)
				elapsed := time.Since(start).Seconds()
				rate := float64(sent) / elapsed
				fmt.Printf("\r  sent: %d  acks: %d  rate: %.0f/sec  elapsed: %.1fs",
					sent, acks, rate, elapsed)
			}
		}
	}()

	wg.Wait()
	close(done)

	elapsed := time.Since(start)
	sent := atomic.LoadInt64(&totalSent)
	acks := atomic.LoadInt64(&totalAcks)
	rate := float64(sent) / elapsed.Seconds()

	fmt.Println()
	fmt.Printf("  Mode:            TCP pipelined\n")
	fmt.Printf("  Orders sent:     %d\n", sent)
	fmt.Printf("  ACKs received:   %d\n", acks)
	fmt.Printf("  Duration:        %v\n", elapsed.Round(time.Millisecond))
	fmt.Printf("  Throughput:      %.0f orders/sec\n", rate)
	fmt.Printf("  Avg latency:     %.1f µs/order\n", float64(elapsed.Microseconds())/float64(sent))
	fmt.Printf("  Clients:         %d\n", numClients)
}

func runUDP(addr string, total, numClients, numSymbols int) {
	perClient := total / numClients
	var totalSent int64

	start := time.Now()
	var wg sync.WaitGroup

	for c := 0; c < numClients; c++ {
		wg.Add(1)
		go func(clientNum int) {
			defer wg.Done()

			udpAddr, err := net.ResolveUDPAddr("udp", addr)
			if err != nil {
				log.Printf("client %d: resolve failed: %v", clientNum, err)
				return
			}
			conn, err := net.DialUDP("udp", nil, udpAddr)
			if err != nil {
				log.Printf("client %d: dial failed: %v", clientNum, err)
				return
			}
			defer conn.Close()
			conn.SetWriteBuffer(4 * 1024 * 1024)

			rng := rand.New(rand.NewSource(int64(clientNum) * 12345))
			basePrices := make([]int64, numSymbols)
			for i := range basePrices {
				basePrices[i] = 10000 + int64(rng.Intn(40000))
			}

			sendBuf := make([]byte, protocol.OrderMsgSize)
			for i := 0; i < perClient; i++ {
				sym := uint32(rng.Intn(numSymbols))
				base := basePrices[sym]
				spread := base / 50
				price := base - spread + int64(rng.Intn(int(2*spread+1)))

				order := &types.Order{
					OrderID:   uint64(clientNum*10000000 + i),
					SymbolID:  sym,
					Side:      types.Side(rng.Intn(2)),
					Price:     price,
					Quantity:  int64(1 + rng.Intn(1000)),
					Timestamp: time.Now().UnixNano(),
					ClientID:  uint32(clientNum),
				}

				protocol.EncodeOrder(sendBuf, order)
				conn.Write(sendBuf)
				atomic.AddInt64(&totalSent, 1)
			}
		}(c)
	}

	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				sent := atomic.LoadInt64(&totalSent)
				elapsed := time.Since(start).Seconds()
				rate := float64(sent) / elapsed
				fmt.Printf("\r  sent: %d  rate: %.0f/sec  elapsed: %.1fs",
					sent, rate, elapsed)
			}
		}
	}()

	wg.Wait()
	close(done)

	elapsed := time.Since(start)
	sent := atomic.LoadInt64(&totalSent)
	rate := float64(sent) / elapsed.Seconds()

	fmt.Println()
	fmt.Println()
	fmt.Printf("  Mode:            UDP fire-and-forget\n")
	fmt.Printf("  Orders sent:     %d\n", sent)
	fmt.Printf("  Duration:        %v\n", elapsed.Round(time.Millisecond))
	fmt.Printf("  Throughput:      %.0f orders/sec\n", rate)
	fmt.Printf("  Clients:         %d\n", numClients)
	fmt.Printf("  Note:            no ACKs — some packets may be lost\n")
}
