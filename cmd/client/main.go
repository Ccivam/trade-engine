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
	addr := flag.String("addr", "localhost:9001", "TCP server address")
	count := flag.Int("n", 100000, "Number of orders to send")
	clients := flag.Int("clients", 4, "Number of concurrent TCP connections")
	symbols := flag.Int("symbols", 100, "Number of different symbols")
	flag.Parse()

	log.Printf("sending %d orders via %d clients to %s (%d symbols)", *count, *clients, *addr, *symbols)

	ordersPerClient := *count / *clients
	var totalAcks int64
	var totalRejects int64

	start := time.Now()

	var wg sync.WaitGroup
	for c := 0; c < *clients; c++ {
		wg.Add(1)
		go func(clientNum int) {
			defer wg.Done()

			conn, err := net.Dial("tcp", *addr)
			if err != nil {
				log.Printf("client %d: connect failed: %v", clientNum, err)
				return
			}
			defer conn.Close()

			rng := rand.New(rand.NewSource(int64(clientNum) * 1000))

			basePrices := make([]int64, *symbols)
			for i := range basePrices {
				basePrices[i] = 10000 + int64(rng.Intn(40000))
			}

			sendBuf := make([]byte, protocol.OrderMsgSize)
			ackBuf := make([]byte, protocol.AckMsgSize)

			for i := 0; i < ordersPerClient; i++ {
				sym := uint32(rng.Intn(*symbols))
				base := basePrices[sym]
				spread := base / 50
				price := base - spread + int64(rng.Intn(int(2*spread+1)))

				order := &types.Order{
					OrderID:   uint64(clientNum*1000000 + i),
					SymbolID:  sym,
					Side:      types.Side(rng.Intn(2)),
					Price:     price,
					Quantity:  int64(1 + rng.Intn(1000)),
					Timestamp: time.Now().UnixNano(),
					ClientID:  uint32(clientNum),
				}

				protocol.EncodeOrder(sendBuf, order)

				if _, err := conn.Write(sendBuf); err != nil {
					log.Printf("client %d: write error: %v", clientNum, err)
					return
				}

				if _, err := io.ReadFull(conn, ackBuf); err != nil {
					log.Printf("client %d: ack read error: %v", clientNum, err)
					return
				}

				if ackBuf[0] == protocol.AckAccepted {
					atomic.AddInt64(&totalAcks, 1)
				} else {
					atomic.AddInt64(&totalRejects, 1)
				}
			}
		}(c)
	}

	wg.Wait()
	elapsed := time.Since(start)

	acks := atomic.LoadInt64(&totalAcks)
	rejects := atomic.LoadInt64(&totalRejects)
	total := acks + rejects
	rate := float64(total) / elapsed.Seconds()

	fmt.Println()
	fmt.Printf("  Orders sent:     %d\n", total)
	fmt.Printf("  Accepted:        %d\n", acks)
	fmt.Printf("  Rejected:        %d\n", rejects)
	fmt.Printf("  Duration:        %v\n", elapsed.Round(time.Millisecond))
	fmt.Printf("  Throughput:      %.0f orders/sec\n", rate)
	fmt.Printf("  Latency (avg):   %.1f µs/order\n", float64(elapsed.Microseconds())/float64(total))
}
