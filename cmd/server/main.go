package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trade-engine/engine"
	"trade-engine/network"
	"trade-engine/types"
)

func main() {
	tcpAddr := flag.String("tcp", ":9001", "TCP listen address for orders")
	udpAddr := flag.String("udp", ":9002", "UDP listen address for orders")
	bcastAddr := flag.String("broadcast", "239.1.1.1:9100", "UDP multicast address for trade output")
	walPath := flag.String("wal", "data/orders.wal", "Path to the write-ahead log file")
	workers := flag.Int("workers", 0, "Number of matcher workers (0 = auto, uses all CPU cores)")
	flag.Parse()

	log.SetFlags(log.Ltime | log.Lmicroseconds | log.Lshortfile)
	log.Println("trade matching engine starting")

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("failed to create data directory: %v", err)
	}

	broadcaster, err := network.NewTradeBroadcaster(*bcastAddr)
	if err != nil {

		log.Printf("warning: multicast not available (%v), trades will be logged only", err)
		broadcaster = nil
	}

	cfg := engine.DefaultConfig(*walPath)
	cfg.NumWorkers = *workers

	if broadcaster != nil {
		cfg.OnTrade = broadcaster.Broadcast
	} else {
		cfg.OnTrade = func(t types.Trade) {
			log.Printf("TRADE: buy=%d sell=%d sym=%d price=%d qty=%d",
				t.BuyOrderID, t.SellOrderID, t.SymbolID, t.Price, t.Quantity)
		}
	}

	eng, err := engine.New(cfg)
	if err != nil {
		log.Fatalf("failed to start engine: %v", err)
	}

	tcpServer := network.NewTCPServer(*tcpAddr, eng)
	if err := tcpServer.Start(); err != nil {
		log.Fatalf("failed to start TCP server: %v", err)
	}

	udpServer := network.NewUDPServer(*udpAddr, eng)
	if err := udpServer.Start(); err != nil {
		log.Fatalf("failed to start UDP server: %v", err)
	}

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			orders, trades := eng.Stats()
			log.Printf("stats: orders=%d trades=%d", orders, trades)
		}
	}()

	log.Println("engine ready, accepting orders ===")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh

	log.Printf("received %s, shutting down...", sig)

	tcpServer.Stop()
	udpServer.Stop()

	if err := eng.Shutdown(); err != nil {
		log.Printf("engine shutdown error: %v", err)
	}

	if broadcaster != nil {
		broadcaster.Close()
	}

	orders, trades := eng.Stats()
	log.Printf("engine stopped: %d orders processed, %d trades executed ===", orders, trades)
}
